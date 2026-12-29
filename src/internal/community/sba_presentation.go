package community

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"path"
	"strings"

	_ "golang.org/x/image/webp"
	"scriptboard/src/internal/sba"
)

// ReadPackagePresentation only inflates the SBA manifest and IR, plus optional
// screenshots when requested. Installation always reads the actual provider.
func ReadPackagePresentation(raw []byte, withPreviews bool) (WidgetBundle, error) {
	return readComponentArchive(raw, true, withPreviews)
}

// Index once. Both paths must agree which files the author published, including
// for a single enclosing directory. Do not inflate unrelated ZIP entries.
func readComponentArchive(raw []byte, catalog, withPreviews bool) (WidgetBundle, error) {
	var b WidgetBundle
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return b, err
	}
	files := make(map[string]*zip.File, len(z.File))
	manifest := ""
	var total uint64
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !validSBAFile(f.Name) || files[f.Name] != nil || !f.Mode().IsRegular() {
			return b, fmt.Errorf("invalid or duplicate component resource %q", f.Name)
		}
		if f.UncompressedSize64 > maxZipFileBytes || total+f.UncompressedSize64 > maxZipTotalBytes {
			return b, fmt.Errorf("package size limit exceeded at %s", f.Name)
		}
		total += f.UncompressedSize64
		files[f.Name] = f
		if path.Base(f.Name) == "manifest.json" && strings.Count(f.Name, "/") <= 1 {
			if manifest != "" {
				return b, errors.New("expected one component manifest")
			}
			manifest = f.Name
		}
	}
	if manifest == "" {
		return b, errors.New("expected one component manifest")
	}
	prefix := strings.TrimSuffix(manifest, "manifest.json")
	var header []byte
	read := func(name string) ([]byte, error) {
		if name == "manifest.json" && header != nil {
			return header, nil
		}
		f := files[prefix+name]
		if f == nil {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer r.Close()
		data, err := io.ReadAll(io.LimitReader(r, maxZipFileBytes+1))
		if err != nil {
			return nil, err
		}
		if len(data) > maxZipFileBytes {
			return nil, fmt.Errorf("package resource exceeds limit: %s", name)
		}
		return data, nil
	}
	header, err = read("manifest.json")
	if err != nil {
		return b, err
	}
	var probe struct {
		Format        *string
		FormatVersion *int
		Entry         string
	}
	if err = json.Unmarshal(header, &probe); err != nil {
		return b, err
	}
	if probe.Format == nil && probe.FormatVersion == nil && probe.Entry != sba.ModelFile {
		return UnpackWidgetZip(raw)
	}
	if !catalog {
		return parseSBA(read)
	}
	c, err := readSBAMetadata(read)
	if err != nil {
		return b, err
	}
	b.Detail = WidgetDetail{Manifest: c.Manifest.Widget, SBA: &c}
	if withPreviews {
		if err = readSBAPreviews(read, c.Manifest, &b); err != nil {
			return WidgetBundle{}, err
		}
	}
	return b, nil
}

func readSBAMetadata(read func(string) ([]byte, error)) (SBAContent, error) {
	var c SBAContent
	decode := func(name string, dst any) error {
		data, err := read(name)
		if err != nil {
			return err
		}
		if err = strictJSON(data, dst); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
	if err := decode("manifest.json", &c.Manifest); err != nil {
		return c, err
	}
	if c.Manifest.Format != sba.Format || c.Manifest.FormatVersion != sba.Version || c.Manifest.Entry != sba.ModelFile {
		return c, errors.New("unsupported SBA format, version or entry")
	}
	if err := decode(sba.ModelFile, &c.Definition); err != nil {
		return c, err
	}
	return c, c.validateMetadata()
}

func readSBAPreviews(read func(string) ([]byte, error), m SBAManifest, b *WidgetBundle) error {
	var err error
	if m.Preview != "" {
		if b.PreviewLight, err = read(m.Preview); err != nil {
			return err
		}
	}
	if m.PreviewDark != "" {
		if b.PreviewDark, err = read(m.PreviewDark); err != nil {
			return err
		}
	}
	return validatePreviews(m, *b)
}

// Check actual headers, independent of the author's file extensions. Catalog
// extraction and install do not need to allocate full-resolution bitmaps.
func validatePreviews(m SBAManifest, b WidgetBundle) error {
	for _, p := range []struct {
		name string
		data []byte
	}{{m.Preview, b.PreviewLight}, {m.PreviewDark, b.PreviewDark}} {
		if p.name == "" {
			continue
		}
		cfg, format, err := image.DecodeConfig(bytes.NewReader(p.data))
		if err != nil || (format != "png" && format != "jpeg" && format != "webp") {
			return fmt.Errorf("%s: expected a PNG, JPEG or WebP preview", p.name)
		}
		if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 8<<20 {
			return fmt.Errorf("%s: preview dimensions exceed 8192 per side or 8 Mi pixels", p.name)
		}
	}
	return nil
}
