package mcpsvc

import "testing"

func TestPreviewIconLookupResolvesCommonLucideNames(t *testing.T) {
	for _, name := range []string{"camera", "tv", "newspaper", "activity"} {
		if svg := previewIconLookup(name); svg == nil {
			t.Errorf("previewIconLookup(%q) = nil, want non-nil SVG", name)
		}
	}
	if svg := previewIconLookup("lucide:camera"); svg == nil {
		t.Error("previewIconLookup(lucide:camera) = nil")
	}
}
