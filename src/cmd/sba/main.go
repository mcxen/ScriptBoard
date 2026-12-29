// Command sba builds or inspects one component package offline. It does not
// install, start, fetch or publish components.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sbapreview"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: sba pack|wrap|inspect|catalog [flags]; see docs/sba.md")
	}
	fs := flag.NewFlagSet("sba "+args[0], flag.ContinueOnError)
	in := fs.String("in", "", "input directory or file")
	output := fs.String("out", "", "output .sba (pack/wrap) or empty/new directory (catalog)")
	id := fs.String("id", "", "stable component id (loose source)")
	name := fs.String("name", "", "display name")
	version := fs.String("version", "", "component release version")
	optimize := fs.Bool("optimize-previews", false, "losslessly recompress PNG previews, only if the resulting package is smaller (pack/wrap)")
	tag := fs.String("tag", "", "local Git release tag (pack)")
	revision := fs.String("revision", "", "full Git commit ID supplied by publisher (pack)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *in == "" || fs.NArg() != 0 {
		return errors.New("expected -in and no positional arguments")
	}
	if (*tag != "" || *revision != "") && args[0] != "pack" {
		return errors.New("-tag and -revision are pack flags")
	}
	if *optimize && args[0] != "pack" && args[0] != "wrap" {
		return errors.New("-optimize-previews is a pack/wrap flag")
	}
	var b community.WidgetBundle
	var err error
	switch args[0] {
	case "pack":
		b, err = community.ReadSBADir(os.DirFS(*in))
	case "wrap", "inspect", "catalog":
		var raw []byte
		raw, err = os.ReadFile(*in)
		if err != nil {
			return err
		}
		k := strings.ToLower(filepath.Ext(*in))
		if args[0] == "inspect" || args[0] == "catalog" {
			b, err = community.ReadPackagePresentation(raw, args[0] == "catalog")
		} else if k == ".zip" || k == ".sbwidget" || k == ".sba" {
			b, err = community.OpenComponentPackage(raw)
		} else {
			adapter := map[string]string{".js": "js", ".bar": "bar", ".json": "table"}[k]
			if adapter == "" {
				return fmt.Errorf("unsupported input %s", k)
			}
			if *id == "" || *version == "" {
				return errors.New("loose input requires -id and -version")
			}
			n := *name
			if n == "" {
				n = *id
			}
			b.Detail = community.WidgetDetail{Manifest: community.Widget{ID: *id, Name: n, Version: *version, Kind: adapter}, Source: string(raw)}
		}
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	if err != nil {
		return err
	}
	if b.Detail.SBA == nil {
		m := b.Detail.Manifest
		if *id != "" {
			m.ID = *id
		}
		if *name != "" {
			m.Name = *name
		}
		if *version != "" {
			m.Version = *version
		}
		c, e := community.AdaptSource(m, b.Detail.Source)
		if e != nil {
			return e
		}
		b.Detail.SBA = c
	}
	if *tag != "" || *revision != "" {
		m := &b.Detail.SBA.Manifest
		r, err := publicationRevision(m.ID, m.Version, *tag, *revision)
		if err != nil {
			return err
		}
		m.Source = r
	}
	if args[0] == "inspect" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(b.Detail.SBA.Listing())
	}
	if args[0] == "catalog" {
		if *output == "" {
			return errors.New("expected -out catalog directory")
		}
		return writeCatalog(*output, b)
	}
	if *output == "" {
		return errors.New("expected -out filename.sba")
	}
	var payload []byte
	if *optimize {
		var size sbapreview.SizeChange
		payload, size, err = sbapreview.PackCompact(b)
		if err == nil {
			fmt.Fprintf(out, "preview bytes: %d -> %d, package bytes: %d -> %d\n", size.OriginalPreviewBytes, size.FinalPreviewBytes, size.OriginalPackageBytes, size.FinalPackageBytes)
		}
	} else {
		payload, err = community.PackSBA(b)
	}
	if err != nil {
		return err
	}
	if err = os.WriteFile(*output, payload, 0644); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: %d bytes\n", *output, len(payload))
	return nil
}

// publicationRevision records explicitly supplied release metadata. The
// publisher resolves its tag locally; the package CLI never invokes Git.
func publicationRevision(id, version, tag, revision string) (*community.Revision, error) {
	if tag != "v"+version && tag != id+"/v"+version {
		return nil, fmt.Errorf("release tag must be v%s or %s/v%s", version, id, version)
	}
	revision = strings.ToLower(revision)
	if len(revision) != 40 && len(revision) != 64 {
		return nil, errors.New("expected a full Git revision with -tag")
	}
	for _, c := range revision {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return nil, errors.New("expected a hexadecimal Git revision")
		}
	}
	return &community.Revision{Tag: tag, Revision: revision}, nil
}

// writeCatalog extracts only the publication listing and the previews, never
// the provider, IR, mock data, or source documents. Preview names are stable
// and relative to listing.json, regardless of paths used inside the package.
func writeCatalog(dir string, b community.WidgetBundle) error {
	listing := b.Detail.SBA.Listing()
	previews := []struct {
		name *string
		stem string
		data []byte
	}{
		{&listing.Preview, "preview", b.PreviewLight},
		{&listing.PreviewDark, "preview-dark", b.PreviewDark},
	}
	for _, p := range previews {
		*p.name = ""
		if len(p.data) == 0 {
			continue
		}
		var ext string
		switch http.DetectContentType(p.data) {
		case "image/png":
			ext = ".png"
		case "image/jpeg":
			ext = ".jpg"
		case "image/webp":
			ext = ".webp"
		default:
			return fmt.Errorf("unsupported %s image type (expected PNG, JPEG or WebP)", p.stem)
		}
		*p.name = p.stem + ext
	}
	// Build the listing before touching the destination. Ask for a clean
	// directory so an old version's previews or source don't leak into the
	// display-only output.
	raw, err := json.MarshalIndent(listing, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return errors.New("catalog output directory must be empty")
	}
	for _, p := range previews {
		if *p.name != "" {
			if err := os.WriteFile(filepath.Join(dir, *p.name), p.data, 0644); err != nil {
				return err
			}
		}
	}
	return os.WriteFile(filepath.Join(dir, "listing.json"), append(raw, '\n'), 0644)
}
