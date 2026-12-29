package sbapreview

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"scriptboard/src/internal/community"
	"testing"
)

func testImage(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 123, 71))
	for y := 0; y < 71; y++ {
		for x := 0; x < 123; x++ {
			img.SetNRGBA(x, y, color.NRGBA{uint8(x), uint8(y), uint8(x + y), uint8((x % 4) * 85)})
		}
	}
	var b bytes.Buffer
	e := png.Encoder{CompressionLevel: png.NoCompression}
	if err := e.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	raw := b.Bytes()
	// Insert a textual metadata chunk before IDAT; compression must retain it.
	var extra bytes.Buffer
	n := []byte("Description\x00Offline preview")
	var word [4]byte
	binary.BigEndian.PutUint32(word[:], uint32(len(n)))
	extra.Write(word[:])
	extra.WriteString("tEXt")
	extra.Write(n)
	binary.BigEndian.PutUint32(word[:], crc32.ChecksumIEEE(append([]byte("tEXt"), n...)))
	extra.Write(word[:])
	return append(append(append([]byte(nil), raw[:33]...), extra.Bytes()...), raw[33:]...)
}

func assertSamePixels(t *testing.T, a, b []byte) {
	t.Helper()
	i, e := png.Decode(bytes.NewReader(a))
	if e != nil {
		t.Fatal(e)
	}
	j, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	if i.Bounds() != j.Bounds() {
		t.Fatal("bounds differ")
	}
	for y := i.Bounds().Min.Y; y < i.Bounds().Max.Y; y++ {
		for x := i.Bounds().Min.X; x < i.Bounds().Max.X; x++ {
			// PNG stores straight alpha: compare exact decoded colors, including
			// RGB at fully transparent pixels, not just premultiplied values.
			if !reflect.DeepEqual(i.At(x, y), j.At(x, y)) {
				t.Fatalf("pixel differs (%d,%d): %v %v", x, y, i.At(x, y), j.At(x, y))
			}
		}
	}
}
func TestOptimizePNGLosslessAndMetadata(t *testing.T) {
	raw := testImage(t)
	out, err := OptimizePNG(raw)
	if err != nil || len(out) >= len(raw) {
		t.Fatalf("size %d -> %d, %v", len(raw), len(out), err)
	}
	assertSamePixels(t, raw, out)
	if !bytes.Contains(out, []byte("Description\x00Offline preview")) {
		t.Fatal("metadata lost")
	}
	again, err := OptimizePNG(out)
	if err != nil || !bytes.Equal(out, again) {
		t.Fatalf("second optimization unstable: %v", err)
	}
	other := []byte("not a PNG")
	got, err := OptimizePNG(other)
	if err != nil || !bytes.Equal(got, other) {
		t.Fatal("other preview changed")
	}
}
func TestPackCompactNeverIncreasesFullArchive(t *testing.T) {
	img := testImage(t)
	b := community.WidgetBundle{Detail: community.WidgetDetail{Manifest: community.Widget{ID: "opt", Kind: "js", Name: "opt", Version: "1.0.0"}, Source: "export function render(){return {}}"}, PreviewLight: img, PreviewDark: img}
	base, err := community.PackSBA(b)
	if err != nil {
		t.Fatal(err)
	}
	packed, stats, err := PackCompact(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(packed) != stats.FinalPackageBytes || len(packed) > len(base) || stats.CandidatePreviewBytes >= stats.OriginalPreviewBytes {
		t.Fatalf("bad decision: %+v", stats)
	}
	out, err := community.OpenComponentPackage(packed)
	if err != nil {
		t.Fatal(err)
	}
	assertSamePixels(t, img, out.PreviewLight)
	assertSamePixels(t, img, out.PreviewDark)
	if out.Detail.Source != b.Detail.Source {
		t.Fatal("source changed")
	}
}
