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
	"slices"
	"sort"
	"strings"

	"scriptboard/src/internal/sba"
)

// Publication metadata is read without executing the provider.
type RuntimeAPI struct {
	Min int `json:"min"`
}
type Revision struct {
	Tag      string `json:"tag,omitempty"`
	Revision string `json:"revision,omitempty"`
}

// SBAPresentation is an author's static catalog statement for an opaque
// native adapter, not an additional view definition or a scheduler setting.
type SBAPresentation struct {
	Windows      []string `json:"windows"`
	DetailLayout string   `json:"detailLayout,omitempty"`
}
type SBAManifest struct {
	Widget
	Presentation  *SBAPresentation           `json:"presentation,omitempty"`
	Format        string                     `json:"format"`
	FormatVersion int                        `json:"formatVersion"`
	Entry         string                     `json:"entry"`
	HostAPI       RuntimeAPI                 `json:"hostApi"`
	Source        *Revision                  `json:"source,omitempty"`
	Extensions    map[string]json.RawMessage `json:"extensions,omitempty"`
}

// Original provider source and structural definition are kept for lossless
// re-export; Detail.Source is what the existing host importer consumes.
type SBAContent struct {
	Manifest       SBAManifest    `json:"manifest"`
	Definition     sba.Definition `json:"definition"`
	ProviderSource string         `json:"providerSource"`
}
type SBAListing struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Version      string    `json:"version"`
	Summary      string    `json:"summary,omitempty"`
	Icon         string    `json:"icon,omitempty"`
	DetailLayout string    `json:"detailLayout,omitempty"`
	ViewPolicy   string    `json:"viewPolicy"`
	Storage      string    `json:"storage,omitempty"`
	Windows      []string  `json:"windows,omitempty"`
	Preview      string    `json:"preview,omitempty"`
	PreviewDark  string    `json:"previewDark,omitempty"`
	Revision     *Revision `json:"source,omitempty"`
}

func (c SBAContent) Listing() SBAListing {
	m := c.Manifest
	policy := "native"
	if c.Definition.Provider.Adapter == "model-js" {
		policy = "explicit"
	}
	windows := c.Definition.WindowNames()
	layout := ""
	if policy == "native" && m.Presentation != nil {
		for _, n := range sba.WindowOrder {
			if slices.Contains(m.Presentation.Windows, n) {
				windows = append(windows, n)
			}
		}
		layout = m.Presentation.DetailLayout
	}
	return SBAListing{DetailLayout: layout, ID: m.ID, Name: m.Name, Version: m.Version, Summary: m.Description, Icon: m.Icon, ViewPolicy: policy, Storage: c.Definition.Storage, Windows: windows, Preview: m.Preview, PreviewDark: m.PreviewDark, Revision: m.Source}
}

func validSBAFile(s string) bool {
	return s != "." && fs.ValidPath(s) && !strings.ContainsAny(s, ":\\")
}

func (c SBAContent) validate() error {
	if err := c.validateMetadata(); err != nil {
		return err
	}
	if strings.TrimSpace(c.ProviderSource) == "" {
		return errors.New("SBA package is missing the provider source")
	}
	return nil
}
func (c SBAContent) validateMetadata() error {
	m := c.Manifest
	if m.Format != sba.Format || m.FormatVersion != sba.Version || m.Entry != sba.ModelFile {
		return fmt.Errorf("unsupported SBA format or entry: %q/%d %q", m.Format, m.FormatVersion, m.Entry)
	}
	if m.HostAPI.Min != 1 {
		return fmt.Errorf("unsupported SBA host API minimum %d", m.HostAPI.Min)
	}
	if strings.TrimSpace(m.ID) == "" || strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Version) == "" {
		return errors.New("SBA manifest needs a stable id, name and version")
	}
	if err := c.Definition.Validate(); err != nil {
		return err
	}
	if n := m.Presentation; n != nil {
		if c.Definition.Provider.Adapter == "model-js" {
			return errors.New("model-js derives catalog windows from its IR")
		}
		seen := map[string]bool{}
		for _, w := range n.Windows {
			if seen[w] || !slices.Contains(sba.WindowOrder, w) {
				return fmt.Errorf("invalid declared presentation window %q", w)
			}
			seen[w] = true
		}
		if n.DetailLayout != "" && (!seen["detail"] || !slices.Contains([]string{"centered", "split", "full"}, n.DetailLayout)) {
			return errors.New("declared detail layout requires a supported detail window")
		}
	}
	p := c.Definition.Provider
	// kind/file are legacy aliases on the envelope, not alternative providers.
	if (m.File != "" && m.File != p.Entry) || (m.Kind != "" && m.Kind != p.Adapter) {
		return errors.New("manifest kind/file contradicts the single IR provider")
	}
	used := map[string]bool{"manifest.json": true, sba.ModelFile: true, "README.md": true, "CHANGELOG.md": true, "mock.json": true}
	for _, n := range []string{p.Entry, m.Preview, m.PreviewDark} {
		if n == "" {
			continue
		}
		if !validSBAFile(n) || used[n] {
			return fmt.Errorf("invalid or duplicate package resource %q", n)
		}
		used[n] = true
	}
	return nil
}

type TableTemplate struct {
	Columns []string `json:"columns"`
}

// Table packages are templates. Data rows and bindings from a user's store are
// not published, installed or silently overlapped with another schema.
func ReadTableTemplate(source string) (TableTemplate, error) {
	var t TableTemplate
	if err := strictJSON([]byte(source), &t); err != nil {
		return t, err
	}
	if len(t.Columns) == 0 {
		return t, errors.New("table template needs columns")
	}
	for _, s := range t.Columns {
		if strings.TrimSpace(s) == "" {
			return t, errors.New("empty table column")
		}
	}
	return t, nil
}

func strictJSON(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return errors.New("unexpected content after JSON document")
	}
	return nil
}

func (c SBAContent) runtimeSource() (kind, source string, e error) {
	if e = c.validate(); e != nil {
		return "", "", e
	}
	p := c.Definition.Provider
	switch p.Adapter {
	case "model-js":
		body, err := c.Definition.BarSource(c.Manifest.ID, c.Manifest.Name, c.Manifest.Version, c.ProviderSource)
		return "bar", body, err
	case "table":
		_, err := ReadTableTemplate(c.ProviderSource)
		return "table", c.ProviderSource, err
	default:
		return p.Adapter, c.ProviderSource, nil
	}
}

// AdaptSource wraps authored source exactly as received; no JS is run here.
func AdaptSource(m Widget, source string) (*SBAContent, error) {
	if m.Kind == "" {
		if strings.HasPrefix(strings.TrimSpace(source), "<bar") {
			m.Kind = "bar"
		} else {
			m.Kind = "js"
		}
	}
	if m.File == "" {
		switch m.Kind {
		case "table":
			m.File = "table.json"
		case "js", "bar":
			m.File = "widget." + m.Kind
		default:
			return nil, fmt.Errorf("unsupported native adapter %s", m.Kind)
		}
	}
	c := &SBAContent{Manifest: SBAManifest{Widget: m, Format: sba.Format, FormatVersion: 1, Entry: sba.ModelFile, HostAPI: RuntimeAPI{Min: 1}}, Definition: sba.Native(m.Kind, m.File), ProviderSource: source}
	_, _, err := c.runtimeSource()
	return c, err
}

func canonicalBytes(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	return append(b, '\n'), err
}

// PackSBA writes a stable single-component snapshot. Legacy ZIP writers are
// unchanged. Neither application settings nor other releases are serialized.
func PackSBA(b WidgetBundle) ([]byte, error) {
	var c SBAContent
	if b.Detail.SBA != nil {
		c = *b.Detail.SBA
	} else {
		a, e := AdaptSource(b.Detail.Manifest, b.Detail.Source)
		if e != nil {
			return nil, e
		}
		c = *a
	}
	if len(b.PreviewLight) > 0 && c.Manifest.Preview == "" {
		c.Manifest.Preview = "preview" + previewExt(b.PreviewLight, ".png")
	}
	if len(b.PreviewDark) > 0 && c.Manifest.PreviewDark == "" {
		c.Manifest.PreviewDark = "preview-dark" + previewExt(b.PreviewDark, ".png")
	}
	if c.Manifest.Preview != "" && len(b.PreviewLight) == 0 || c.Manifest.PreviewDark != "" && len(b.PreviewDark) == 0 {
		return nil, errors.New("SBA declared preview is missing")
	}
	if _, _, err := c.runtimeSource(); err != nil {
		return nil, err
	}
	m, err := canonicalBytes(c.Manifest)
	if err != nil {
		return nil, err
	}
	d, err := canonicalBytes(c.Definition)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{"manifest.json": m, sba.ModelFile: d, c.Definition.Provider.Entry: []byte(c.ProviderSource)}
	for k, s := range map[string]string{"README.md": b.Detail.Readme, "CHANGELOG.md": b.Detail.Changelog} {
		if s != "" {
			files[k] = []byte(s)
		}
	}
	if len(b.Detail.Mock) > 0 {
		if !json.Valid(b.Detail.Mock) {
			return nil, errors.New("invalid mock.json")
		}
		files["mock.json"] = b.Detail.Mock
	}
	if len(b.PreviewLight) > 0 {
		files[c.Manifest.Preview] = b.PreviewLight
	}
	if len(b.PreviewDark) > 0 {
		files[c.Manifest.PreviewDark] = b.PreviewDark
	}
	names := make([]string, 0, len(files))
	total := 0
	for k, v := range files {
		if len(v) > maxZipFileBytes {
			return nil, fmt.Errorf("package resource too large: %s", k)
		}
		total += len(v)
		names = append(names, k)
	}
	if total > maxZipTotalBytes {
		return nil, errors.New("package resources exceed bundle limit")
	}
	sort.Strings(names)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, k := range names {
		if e := writeZipFile(z, k, files[k]); e != nil {
			return nil, e
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ReadSBADir reads only referenced resources and the fixed optional documents.
// A real directory and the same bytes in a ZIP use precisely the same parser.
func ReadSBADir(src fs.FS) (WidgetBundle, error) {
	read := func(n string) ([]byte, error) {
		if !validSBAFile(n) {
			return nil, fmt.Errorf("invalid resource path %q", n)
		}
		f, e := src.Open(n)
		if e != nil {
			return nil, e
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, maxZipFileBytes+1))
		if e == nil && len(b) > maxZipFileBytes {
			e = fmt.Errorf("package resource exceeds limit: %s", n)
		}
		return b, e
	}
	return parseSBA(read)
}

func parseSBA(read func(string) ([]byte, error)) (WidgetBundle, error) {
	var b WidgetBundle
	var c SBAContent
	raw, e := read("manifest.json")
	if e != nil {
		return b, e
	}
	if e = json.Unmarshal(raw, &c.Manifest); e != nil {
		return b, e
	}
	if c.Manifest.Format != sba.Format || c.Manifest.FormatVersion != sba.Version || c.Manifest.Entry != sba.ModelFile {
		return b, errors.New("not a supported SBA v1 manifest")
	}
	raw, e = read(sba.ModelFile)
	if e != nil {
		return b, e
	}
	if e = strictJSON(raw, &c.Definition); e != nil {
		return b, e
	}
	if e = c.Definition.Validate(); e != nil {
		return b, e
	}
	raw, e = read(c.Definition.Provider.Entry)
	if e != nil {
		return b, e
	}
	c.ProviderSource = string(raw)
	k, source, e := c.runtimeSource()
	if e != nil {
		return b, e
	}
	m := c.Manifest.Widget
	m.Kind = k
	m.File = c.Definition.Provider.Entry
	if k != c.Definition.Provider.Adapter {
		m.File = "widget.bar"
		m.SHA256 = ""
	}
	b.Detail = WidgetDetail{Manifest: m, Source: source, SBA: &c}
	if m.Preview != "" {
		b.PreviewLight, e = read(m.Preview)
		if e != nil {
			return b, e
		}
	}
	if m.PreviewDark != "" {
		b.PreviewDark, e = read(m.PreviewDark)
		if e != nil {
			return b, e
		}
	}
	optional := func(name string) ([]byte, error) {
		v, e := read(name)
		if errors.Is(e, fs.ErrNotExist) {
			return nil, nil
		}
		return v, e
	}
	if raw, e = optional("README.md"); e != nil {
		return b, e
	}
	b.Detail.Readme = string(raw)
	if raw, e = optional("CHANGELOG.md"); e != nil {
		return b, e
	}
	b.Detail.Changelog = string(raw)
	if raw, e = optional("mock.json"); e != nil {
		return b, e
	}
	if len(raw) > 0 && !json.Valid(raw) {
		return b, errors.New("invalid mock.json")
	}
	b.Detail.Mock = raw
	return b, nil
}

// OpenComponentPackage recognizes SBA by manifest, not by filename. Existing
// flat and one-folder-deep community ZIPs keep their original import semantics.
func OpenComponentPackage(raw []byte) (WidgetBundle, error) {
	files, err := readSafeZip(raw)
	if err != nil {
		return WidgetBundle{}, err
	}
	prefix := ""
	if _, ok := files["manifest.json"]; !ok {
		var opts []string
		for k := range files {
			if path.Base(k) == "manifest.json" && strings.Count(k, "/") == 1 {
				opts = append(opts, k)
			}
		}
		if len(opts) != 1 {
			return WidgetBundle{}, errors.New("expected one component manifest")
		}
		prefix = strings.TrimSuffix(opts[0], "manifest.json")
	}
	var format struct {
		Format string `json:"format"`
	}
	if err = json.Unmarshal(files[prefix+"manifest.json"], &format); err != nil {
		return WidgetBundle{}, err
	}
	if format.Format == "" {
		return parseBundleFromFiles(prefix, files)
	}
	if format.Format != sba.Format {
		return WidgetBundle{}, fmt.Errorf("unsupported component package format %q", format.Format)
	}
	return parseSBA(func(n string) ([]byte, error) {
		b, ok := files[prefix+n]
		if !ok {
			return nil, &fs.PathError{Op: "open", Path: n, Err: fs.ErrNotExist}
		}
		return b, nil
	})
}

// SameColumns preserves existing table rows on compatible template upgrades.
func SameColumns(a, b []string) bool { return slices.Equal(a, b) }
