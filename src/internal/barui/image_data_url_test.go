package barui

import (
	"bytes"
	"encoding/base64"
	"net/url"
	"testing"
)

func TestDecodeDataURLBytesAcceptsBase64AndEscapedPayloads(t *testing.T) {
	raw := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>")
	for _, test := range []struct {
		name string
		src  string
	}{
		{"base64", "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(raw)},
		{"escaped", "data:image/svg+xml;charset=utf-8," + url.PathEscape(string(raw))},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := decodeDataURLBytes(test.src); !bytes.Equal(got, raw) {
				t.Fatalf("decodeDataURLBytes = %q, want %q", got, raw)
			}
		})
	}
}
