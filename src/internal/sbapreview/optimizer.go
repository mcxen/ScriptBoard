// Package sbapreview performs optional, lossless optimization of PNG previews.
package sbapreview

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image/png"
	"io"

	"scriptboard/src/internal/community"
)

var signature = []byte{137, 80, 78, 71, 13, 10, 26, 10}

// Bound temporary memory/cost for preview publication; larger images retain
// their original bytes. This is not a resizing or quantization operation.
const maxScanBytes = 64 << 20
const maxPixels = 16_000_000

// OptimizePNG recompresses the original IDAT scanlines without decoding or
// changing their filtering, dimensions, color type, pixels or ancillary
// chunks (ICC profiles, gamma, metadata etc.). Non-PNG assets pass through.
// The returned bytes change only when the complete PNG gets smaller.
func OptimizePNG(raw []byte) ([]byte, error) {
	if !bytes.HasPrefix(raw, signature) {
		return raw, nil
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("decode PNG preview: %w", err)
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return raw, nil
	}
	var scan bytes.Buffer
	first, last := -1, -1
	for i := len(signature); i < len(raw); {
		if len(raw)-i < 12 {
			return nil, fmt.Errorf("truncated PNG preview")
		}
		n := int64(binary.BigEndian.Uint32(raw[i : i+4]))
		if n > int64(len(raw)-i-12) {
			return nil, fmt.Errorf("truncated PNG preview chunk")
		}
		end := i + int(n) + 12
		if string(raw[i+4:i+8]) == "IDAT" {
			if first < 0 {
				first = i
			} else if last != i {
				return nil, fmt.Errorf("nonconsecutive PNG preview data")
			}
			scan.Write(raw[i+8 : end-4])
			last = end
		}
		i = end
	}
	if first < 0 {
		return nil, fmt.Errorf("missing PNG preview data")
	}
	zr, err := zlib.NewReader(bytes.NewReader(scan.Bytes()))
	if err != nil {
		return nil, err
	}
	filtered, err := io.ReadAll(io.LimitReader(zr, maxScanBytes+1))
	ce := zr.Close()
	if err != nil {
		return nil, err
	}
	if ce != nil {
		return nil, ce
	}
	if len(filtered) > maxScanBytes {
		return raw, nil
	}

	var compressed bytes.Buffer
	zw, err := zlib.NewWriterLevel(&compressed, zlib.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err = zw.Write(filtered); err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err = zw.Close(); err != nil {
		return nil, err
	}
	if len(raw)-(last-first)+compressed.Len()+12 >= len(raw) {
		return raw, nil
	}
	// PNG chunks store their length, name, data, and a checksum over name/data.
	// Replace only the run of original IDAT chunks. Copy every other byte.
	var out bytes.Buffer
	out.Write(raw[:first])
	var word [4]byte
	binary.BigEndian.PutUint32(word[:], uint32(compressed.Len()))
	out.Write(word[:])
	out.WriteString("IDAT")
	out.Write(compressed.Bytes())
	check := crc32.NewIEEE()
	check.Write([]byte("IDAT"))
	check.Write(compressed.Bytes())
	binary.BigEndian.PutUint32(word[:], check.Sum32())
	out.Write(word[:])
	out.Write(raw[last:])
	return out.Bytes(), nil
}

type SizeChange struct {
	OriginalPreviewBytes  int  `json:"originalPreviewBytes"`
	CandidatePreviewBytes int  `json:"candidatePreviewBytes"`
	FinalPreviewBytes     int  `json:"finalPreviewBytes"`
	OriginalPackageBytes  int  `json:"originalPackageBytes"`
	CandidatePackageBytes int  `json:"candidatePackageBytes"`
	FinalPackageBytes     int  `json:"finalPackageBytes"`
	Applied               bool `json:"applied"`
}

// PackCompact keeps the current ZIP writer and package schema. Even when the
// individual PNGs shrink, ZIP may already compress their original bytes
// effectively. Compare the complete actual packages and keep the original
// unless the candidate reduces the final shipped size.
func PackCompact(b community.WidgetBundle) ([]byte, SizeChange, error) {
	base, err := community.PackSBA(b)
	if err != nil {
		return nil, SizeChange{}, err
	}
	n := len(b.PreviewLight) + len(b.PreviewDark)
	stats := SizeChange{OriginalPreviewBytes: n, CandidatePreviewBytes: n, FinalPreviewBytes: n,
		OriginalPackageBytes: len(base), CandidatePackageBytes: len(base), FinalPackageBytes: len(base)}
	light, err := OptimizePNG(b.PreviewLight)
	if err != nil {
		return nil, stats, err
	}
	dark, err := OptimizePNG(b.PreviewDark)
	if err != nil {
		return nil, stats, err
	}
	stats.CandidatePreviewBytes = len(light) + len(dark)
	if stats.CandidatePreviewBytes >= n {
		return base, stats, nil
	}
	b.PreviewLight, b.PreviewDark = light, dark
	candidate, err := community.PackSBA(b)
	if err != nil {
		return nil, stats, err
	}
	stats.CandidatePackageBytes = len(candidate)
	if len(candidate) < len(base) {
		stats.Applied = true
		stats.FinalPreviewBytes = stats.CandidatePreviewBytes
		stats.FinalPackageBytes = len(candidate)
		return candidate, stats, nil
	}
	return base, stats, nil
}
