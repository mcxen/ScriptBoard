package community

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"io"
	"path"
	"strings"
	"sync"
)

//go:embed snapshot.zip
var embeddedSnapshotZip []byte

const embeddedWidgetCacheCap = 4

type embeddedWidgetCacheEntry struct {
	id     string
	bundle WidgetBundle
}

var (
	embeddedOnce      sync.Once
	embeddedIdx       IndexResponse
	embeddedFilesByID map[string][]*zip.File
	embeddedOK        bool

	embeddedCacheMu sync.Mutex
	embeddedCache   []embeddedWidgetCacheEntry
)

// EmbeddedSnapshotZip returns the raw built-in offline market snapshot archive.
func EmbeddedSnapshotZip() []byte {
	return embeddedSnapshotZip
}

func initEmbeddedSnapshotIndex() {
	embeddedOnce.Do(func() {
		if len(embeddedSnapshotZip) == 0 {
			return
		}
		zr, err := zip.NewReader(bytes.NewReader(embeddedSnapshotZip), int64(len(embeddedSnapshotZip)))
		if err != nil {
			return
		}
		byID := make(map[string][]*zip.File)
		var indexFile *zip.File
		for _, f := range zr.File {
			if f.FileInfo().IsDir() {
				continue
			}
			clean := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
			clean = strings.TrimPrefix(clean, "./")
			if clean == "." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") || strings.Contains(clean, "/../") {
				continue
			}
			if clean == "index.json" {
				indexFile = f
				continue
			}
			if rest, ok := strings.CutPrefix(clean, "widgets/"); ok {
				if id, _, ok := strings.Cut(rest, "/"); ok && id != "" {
					byID[id] = append(byID[id], f)
				}
			}
		}
		if indexFile == nil {
			return
		}
		rawIdx, err := readZipEntryBytes(indexFile)
		if err != nil {
			return
		}
		var idx IndexResponse
		if err := json.Unmarshal(rawIdx, &idx); err != nil || len(idx.Widgets) == 0 {
			return
		}
		embeddedIdx = idx
		embeddedFilesByID = byID
		embeddedOK = true
	})
}

func readZipEntryBytes(f *zip.File) ([]byte, error) {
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
		return nil, io.ErrShortBuffer
	}
	return raw, nil
}

func readEmbeddedWidgetUncached(id string) (WidgetBundle, bool) {
	initEmbeddedSnapshotIndex()
	if !embeddedOK || id == "" {
		return WidgetBundle{}, false
	}
	zfiles := embeddedFilesByID[id]
	if len(zfiles) == 0 {
		return WidgetBundle{}, false
	}
	prefix := "widgets/" + id + "/"
	files := make(map[string][]byte, len(zfiles))
	for _, f := range zfiles {
		clean := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		clean = strings.TrimPrefix(clean, "./")
		raw, err := readZipEntryBytes(f)
		if err != nil {
			return WidgetBundle{}, false
		}
		files[clean] = raw
	}
	b, err := parseBundleFromFiles(prefix, files)
	if err != nil {
		return WidgetBundle{}, false
	}
	if b.Detail.Manifest.ID == "" {
		for _, w := range embeddedIdx.Widgets {
			if w.ID == id {
				b.Detail.Manifest = w
				break
			}
		}
	}
	return b, true
}

// EmbeddedIndex returns only the lightweight catalog index from the built-in
// offline snapshot without decompressing widget sources or preview images.
func EmbeddedIndex() (IndexResponse, bool) {
	initEmbeddedSnapshotIndex()
	return embeddedIdx, embeddedOK
}

// ForEachEmbeddedWidget streams each bundled widget out of snapshot.zip one at
// a time so callers hydrating disk caches never pin all decompressed widgets in RAM.
func ForEachEmbeddedWidget(fn func(WidgetBundle) bool) bool {
	initEmbeddedSnapshotIndex()
	if !embeddedOK {
		return false
	}
	seen := make(map[string]bool, len(embeddedIdx.Widgets))
	for _, w := range embeddedIdx.Widgets {
		if w.ID == "" || seen[w.ID] {
			continue
		}
		seen[w.ID] = true
		b, ok := readEmbeddedWidgetUncached(w.ID)
		if !ok {
			continue
		}
		if !fn(b) {
			break
		}
	}
	return true
}

// EmbeddedSnapshot returns the parsed built-in offline market snapshot.
// Bundles are unpacked on demand rather than pinned permanently in globals.
func EmbeddedSnapshot() (IndexResponse, []WidgetBundle, map[string]WidgetBundle, bool) {
	initEmbeddedSnapshotIndex()
	if !embeddedOK {
		return IndexResponse{}, nil, nil, false
	}
	bundles := make([]WidgetBundle, 0, len(embeddedIdx.Widgets))
	byID := make(map[string]WidgetBundle, len(embeddedIdx.Widgets))
	ForEachEmbeddedWidget(func(b WidgetBundle) bool {
		bundles = append(bundles, b)
		if b.Detail.Manifest.ID != "" {
			byID[b.Detail.Manifest.ID] = b
		}
		return true
	})
	return embeddedIdx, bundles, byID, true
}

// EmbeddedWidget looks up a single bundled widget by ID using a small bounded
// LRU cache so repeated lookups stay fast without pinning the whole archive.
func EmbeddedWidget(id string) (WidgetBundle, bool) {
	if id == "" {
		return WidgetBundle{}, false
	}
	embeddedCacheMu.Lock()
	for i := len(embeddedCache) - 1; i >= 0; i-- {
		if embeddedCache[i].id == id {
			entry := embeddedCache[i]
			if i != len(embeddedCache)-1 {
				copy(embeddedCache[i:], embeddedCache[i+1:])
				embeddedCache[len(embeddedCache)-1] = entry
			}
			embeddedCacheMu.Unlock()
			return entry.bundle, true
		}
	}
	embeddedCacheMu.Unlock()

	b, ok := readEmbeddedWidgetUncached(id)
	if !ok {
		return WidgetBundle{}, false
	}
	embeddedCacheMu.Lock()
	for i := len(embeddedCache) - 1; i >= 0; i-- {
		if embeddedCache[i].id == id {
			embeddedCache[i].bundle = b
			embeddedCacheMu.Unlock()
			return b, true
		}
	}
	if len(embeddedCache) >= embeddedWidgetCacheCap {
		copy(embeddedCache, embeddedCache[1:])
		embeddedCache[len(embeddedCache)-1] = embeddedWidgetCacheEntry{id: id, bundle: b}
	} else {
		embeddedCache = append(embeddedCache, embeddedWidgetCacheEntry{id: id, bundle: b})
	}
	embeddedCacheMu.Unlock()
	return b, true
}

// ClearEmbeddedCache drops the small in-memory LRU of unpacked offline widgets.
func ClearEmbeddedCache() {
	embeddedCacheMu.Lock()
	embeddedCache = nil
	embeddedCacheMu.Unlock()
}
