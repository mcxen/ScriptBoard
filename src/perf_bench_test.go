package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
)

func BenchmarkCommunityDetailJSFrame(b *testing.B) {
	jsSrc, err := os.ReadFile(filepath.Join("..", "docs", "examples", "agy-resets.js"))
	if err != nil {
		b.Fatal(err)
	}
	a, err := newApp(b.TempDir(), true)
	if err != nil {
		b.Fatal(err)
	}
	defer a.closeBarInstances()

	det := community.WidgetDetail{
		Manifest: community.Widget{
			ID:      "agy-resets-card",
			Kind:    "js",
			Name:    "AgyResets · 卡片版",
			Version: "1.0.0",
			SHA256:  "benchsha123456",
		},
		Source: string(jsSrc),
	}
	a.comm.detailID = det.Manifest.ID
	a.comm.detail = &det
	a.comm.detailTab = 0
	a.ensureDetailSandbox(det)
	a.router.Push("/community/" + det.Manifest.ID)

	tt := ui.NewTester(a.view, 1180, 780)
	tt.Frame()
	tt.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

func BenchmarkCompileScriptRepeated(b *testing.B) {
	jsSrc, err := os.ReadFile(filepath.Join("..", "docs", "examples", "agy-resets.js"))
	if err != nil {
		b.Fatal(err)
	}
	src := string(jsSrc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, err := engine.CompileLang("AgyResets", src, "zh")
		if err != nil || s == nil {
			b.Fatal(err)
		}
	}
}
