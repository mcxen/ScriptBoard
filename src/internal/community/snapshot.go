package community

import (
	_ "embed"
	"sync"
)

//go:embed snapshot.zip
var embeddedSnapshotZip []byte

var (
	embeddedOnce    sync.Once
	embeddedIdx     IndexResponse
	embeddedBundles []WidgetBundle
	embeddedByID    map[string]WidgetBundle
	embeddedOK      bool
)

// EmbeddedSnapshotZip returns the raw built-in offline market snapshot archive.
func EmbeddedSnapshotZip() []byte {
	return embeddedSnapshotZip
}

// EmbeddedSnapshot returns the parsed built-in offline market snapshot, unpacked
// lazily once and indexed by widget ID for O(1) zero-allocation lookups.
func EmbeddedSnapshot() (IndexResponse, []WidgetBundle, map[string]WidgetBundle, bool) {
	embeddedOnce.Do(func() {
		if len(embeddedSnapshotZip) == 0 {
			return
		}
		idx, bundles, err := UnpackSnapshotZip(embeddedSnapshotZip)
		if err != nil || len(idx.Widgets) == 0 {
			return
		}
		byID := make(map[string]WidgetBundle, len(bundles))
		for _, b := range bundles {
			if b.Detail.Manifest.ID != "" {
				byID[b.Detail.Manifest.ID] = b
			}
		}
		embeddedIdx = idx
		embeddedBundles = bundles
		embeddedByID = byID
		embeddedOK = true
	})
	return embeddedIdx, embeddedBundles, embeddedByID, embeddedOK
}

// EmbeddedWidget looks up a single bundled widget by ID in O(1) time.
func EmbeddedWidget(id string) (WidgetBundle, bool) {
	_, _, byID, ok := EmbeddedSnapshot()
	if !ok {
		return WidgetBundle{}, false
	}
	b, found := byID[id]
	return b, found
}
