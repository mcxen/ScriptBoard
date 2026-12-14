package community

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path"
	"strings"
)

const (
	maxZipFileBytes  = 2 << 20  // 2 MB per file inside a widget/snapshot zip
	maxZipTotalBytes = 16 << 20 // 16 MB total uncompressed
)

// WidgetBundle holds all files of a community widget folder or .zip package:
// manifest.json, widget.bar/widget.js, optional CHANGELOG.md, optional mock.json,
// and compressed Light/Dark preview screenshots.
type WidgetBundle struct {
	Detail       WidgetDetail
	PreviewLight []byte
	PreviewDark  []byte
}

// PackWidgetZip packs a single widget into a clean .zip bundle matching the
// market folder convention (manifest.json, widget.bar/.js, CHANGELOG.md, mock.json,
// preview.*, preview-dark.*).
func PackWidgetZip(b WidgetBundle) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if err := writeBundleEntries(zw, "", b); err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// UnpackWidgetZip reads a single widget .zip package (either flat or inside one
// top-level folder like "<id>/manifest.json").
func UnpackWidgetZip(data []byte) (WidgetBundle, error) {
	var out WidgetBundle
	files, err := readSafeZip(data)
	if err != nil {
		return out, err
	}
	prefix := ""
	if _, ok := files["manifest.json"]; !ok {
		for k := range files {
			if strings.HasSuffix(k, "/manifest.json") && strings.Count(k, "/") == 1 {
				prefix = strings.TrimSuffix(k, "manifest.json")
				break
			}
		}
	}
	return parseBundleFromFiles(prefix, files)
}

// PackSnapshotZip creates an offline market-snapshot.zip containing index.json
// and widgets/<id>/... folders for every bundled widget.
func PackSnapshotZip(idx IndexResponse, bundles []WidgetBundle) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	idxBytes, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := writeZipFile(zw, "index.json", append(idxBytes, '\n')); err != nil {
		_ = zw.Close()
		return nil, err
	}
	for _, b := range bundles {
		id := strings.TrimSpace(b.Detail.Manifest.ID)
		if id == "" {
			continue
		}
		if err := writeBundleEntries(zw, "widgets/"+id+"/", b); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// UnpackSnapshotZip reads a market-snapshot.zip archive into an IndexResponse
// and per-widget bundles.
func UnpackSnapshotZip(data []byte) (IndexResponse, []WidgetBundle, error) {
	var idx IndexResponse
	files, err := readSafeZip(data)
	if err != nil {
		return idx, nil, err
	}
	rawIdx, ok := files["index.json"]
	if !ok {
		return idx, nil, errors.New("离线快照缺少 index.json")
	}
	if err := json.Unmarshal(rawIdx, &idx); err != nil {
		return idx, nil, err
	}

	var bundles []WidgetBundle
	seen := map[string]bool{}
	for _, w := range idx.Widgets {
		if w.ID == "" || seen[w.ID] {
			continue
		}
		seen[w.ID] = true
		prefix := "widgets/" + w.ID + "/"
		if _, hasManifest := files[prefix+"manifest.json"]; !hasManifest {
			continue
		}
		b, err := parseBundleFromFiles(prefix, files)
		if err != nil {
			continue
		}
		if b.Detail.Manifest.ID == "" {
			b.Detail.Manifest = w
		}
		bundles = append(bundles, b)
	}
	return idx, bundles, nil
}

func previewExt(raw []byte, fallback string) string {
	if len(raw) >= 3 && raw[0] == 0xFF && raw[1] == 0xD8 && raw[2] == 0xFF {
		return ".jpg"
	}
	if len(raw) >= 12 && string(raw[:4]) == "RIFF" && string(raw[8:12]) == "WEBP" {
		return ".webp"
	}
	if len(raw) >= 8 && raw[0] == 0x89 && raw[1] == 'P' && raw[2] == 'N' && raw[3] == 'G' {
		return ".png"
	}
	if fallback != "" {
		return fallback
	}
	return ".png"
}

func writeBundleEntries(zw *zip.Writer, prefix string, b WidgetBundle) error {
	m := b.Detail.Manifest
	srcName := m.File
	if srcName == "" {
		if m.Kind == "bar" {
			srcName = "widget.bar"
		} else {
			srcName = "widget.js"
		}
		m.File = srcName
	}
	if len(b.PreviewLight) > 0 && m.Preview == "" {
		m.Preview = "preview" + previewExt(b.PreviewLight, ".jpg")
	}
	if len(b.PreviewDark) > 0 && m.PreviewDark == "" {
		m.PreviewDark = "preview-dark" + previewExt(b.PreviewDark, ".jpg")
	}

	mBytes, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := writeZipFile(zw, prefix+"manifest.json", append(mBytes, '\n')); err != nil {
		return err
	}
	if strings.TrimSpace(b.Detail.Source) != "" {
		if err := writeZipFile(zw, prefix+srcName, []byte(b.Detail.Source)); err != nil {
			return err
		}
	}
	if rm := strings.TrimSpace(b.Detail.Readme); rm != "" {
		if err := writeZipFile(zw, prefix+"README.md", []byte(rm+"\n")); err != nil {
			return err
		}
	}
	if cl := strings.TrimSpace(b.Detail.Changelog); cl != "" {
		if err := writeZipFile(zw, prefix+"CHANGELOG.md", []byte(cl+"\n")); err != nil {
			return err
		}
	}
	if len(b.Detail.Mock) > 0 && json.Valid(b.Detail.Mock) {
		if err := writeZipFile(zw, prefix+"mock.json", b.Detail.Mock); err != nil {
			return err
		}
	}
	if len(b.PreviewLight) > 0 {
		name := m.Preview
		if name == "" {
			name = "preview" + previewExt(b.PreviewLight, ".jpg")
		}
		if err := writeZipFile(zw, prefix+name, b.PreviewLight); err != nil {
			return err
		}
	}
	if len(b.PreviewDark) > 0 {
		name := m.PreviewDark
		if name == "" {
			name = "preview-dark" + previewExt(b.PreviewDark, ".jpg")
		}
		if err := writeZipFile(zw, prefix+name, b.PreviewDark); err != nil {
			return err
		}
	}
	return nil
}

func writeZipFile(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func readSafeZip(data []byte) (map[string][]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	files := make(map[string][]byte, len(zr.File))
	var total int64
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		clean := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		clean = strings.TrimPrefix(clean, "./")
		if clean == "." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") || strings.Contains(clean, "/../") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		raw, err := io.ReadAll(io.LimitReader(rc, maxZipFileBytes+1))
		_ = rc.Close()
		if err != nil {
			return nil, err
		}
		if len(raw) > maxZipFileBytes {
			return nil, errors.New("压缩包内单个文件超过 2 MB 上限")
		}
		total += int64(len(raw))
		if total > maxZipTotalBytes {
			return nil, errors.New("压缩包解压总大小超过 16 MB 上限")
		}
		files[clean] = raw
	}
	return files, nil
}

func parseBundleFromFiles(prefix string, files map[string][]byte) (WidgetBundle, error) {
	var out WidgetBundle
	mBytes, ok := files[prefix+"manifest.json"]
	if !ok {
		return out, errors.New("组件包缺少 manifest.json")
	}
	if err := json.Unmarshal(mBytes, &out.Detail.Manifest); err != nil {
		return out, err
	}
	m := &out.Detail.Manifest
	if m.Kind == "" {
		if _, hasBar := files[prefix+"widget.bar"]; hasBar {
			m.Kind = "bar"
		} else {
			m.Kind = "js"
		}
	}
	srcName := m.File
	if srcName == "" {
		if m.Kind == "bar" {
			srcName = "widget.bar"
		} else {
			srcName = "widget.js"
		}
	}
	if sBytes, ok := files[prefix+srcName]; ok {
		out.Detail.Source = string(sBytes)
	}
	if rmBytes, ok := files[prefix+"README.md"]; ok {
		out.Detail.Readme = strings.TrimSpace(string(rmBytes))
	} else if rmBytes, ok := files[prefix+"readme.md"]; ok {
		out.Detail.Readme = strings.TrimSpace(string(rmBytes))
	}
	if clBytes, ok := files[prefix+"CHANGELOG.md"]; ok {
		out.Detail.Changelog = strings.TrimSpace(string(clBytes))
	} else if clBytes, ok := files[prefix+"changelog.md"]; ok {
		out.Detail.Changelog = strings.TrimSpace(string(clBytes))
	}
	if mkBytes, ok := files[prefix+"mock.json"]; ok && json.Valid(mkBytes) {
		out.Detail.Mock = json.RawMessage(mkBytes)
	}

	loadImg := func(explicit string, candidates []string) []byte {
		if explicit != "" {
			if b, ok := files[prefix+explicit]; ok {
				return b
			}
		}
		for _, c := range candidates {
			if b, ok := files[prefix+c]; ok {
				return b
			}
		}
		return nil
	}
	out.PreviewLight = loadImg(m.Preview, []string{"preview.jpg", "preview.jpeg", "preview.webp", "preview.png"})
	out.PreviewDark = loadImg(m.PreviewDark, []string{"preview-dark.jpg", "preview-dark.jpeg", "preview-dark.webp", "preview-dark.png"})
	return out, nil
}
