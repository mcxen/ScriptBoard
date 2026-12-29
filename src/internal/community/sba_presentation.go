package community

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"scriptboard/src/internal/sba"
)

// ReadPackagePresentation is the catalog fast path, not the installer. For an
// SBA, only the manifest and IR are inflated (and the images if requested).
// Provider code, documentation, mocks, and user state are never loaded or run.
// The original legacy ZIP parser remains the fallback. Installation must use
// OpenComponentPackage, which validates the actual payload.
func ReadPackagePresentation(raw []byte, withPreviews bool) (WidgetBundle, error) {
	var b WidgetBundle
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		return b, e
	}
	prefix := ""
	seenRoot := false
	var subs []string
	for _, f := range z.File {
		if f.Name == "manifest.json" {
			seenRoot = true
			break
		}
		if path.Base(f.Name) == "manifest.json" && strings.Count(f.Name, "/") == 1 {
			subs = append(subs, strings.TrimSuffix(f.Name, "manifest.json"))
		}
	}
	if !seenRoot {
		if len(subs) != 1 {
			return OpenComponentPackage(raw)
		}
		prefix = subs[0]
	}
	read := func(name string) ([]byte, error) {
		if !validSBAFile(name) {
			return nil, fmt.Errorf("invalid package resource %q", name)
		}
		f, e := z.Open(prefix + name)
		if e != nil {
			return nil, e
		}
		defer f.Close()
		p, e := io.ReadAll(io.LimitReader(f, maxZipFileBytes+1))
		if e == nil && len(p) > maxZipFileBytes {
			e = fmt.Errorf("package resource exceeds limit: %s", name)
		}
		return p, e
	}
	v, e := read("manifest.json")
	if e != nil {
		if errors.Is(e, fs.ErrNotExist) {
			return OpenComponentPackage(raw)
		}
		return b, e
	}
	var c SBAContent
	if e = json.Unmarshal(v, &c.Manifest); e != nil {
		return b, e
	}
	if c.Manifest.Format == "" {
		return OpenComponentPackage(raw)
	}
	if c.Manifest.Format != sba.Format || c.Manifest.FormatVersion != 1 || c.Manifest.Entry != sba.ModelFile {
		return b, errors.New("unsupported SBA package")
	}
	v, e = read(sba.ModelFile)
	if e != nil {
		return b, e
	}
	if e = strictJSON(v, &c.Definition); e != nil {
		return b, e
	}
	if e = c.validateMetadata(); e != nil {
		return b, e
	}
	b.Detail = WidgetDetail{Manifest: c.Manifest.Widget, SBA: &c}
	if withPreviews && c.Manifest.Preview != "" {
		if b.PreviewLight, e = read(c.Manifest.Preview); e != nil {
			return WidgetBundle{}, e
		}
	}
	if withPreviews && c.Manifest.PreviewDark != "" {
		if b.PreviewDark, e = read(c.Manifest.PreviewDark); e != nil {
			return WidgetBundle{}, e
		}
	}
	return b, nil
}
