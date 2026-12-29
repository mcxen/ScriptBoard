package main

import "testing"

func TestSummaryUsesMedianAndNearestRankP95(t *testing.T) {
	got := summary([]float64{100, 1, 3, 2})
	if got.N != 4 || got.MedianUS != 2.5 || got.P95US != 100 {
		t.Fatalf("%+v", got)
	}
}

func TestOfflineBenchmarkEquivalentFixtures(t *testing.T) {
	r, err := execute("../../../examples/sba/waterlog", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Cases) != 7 || r.Samples != 2 {
		t.Fatalf("wrong case count: %+v", r)
	}
	for _, c := range r.Cases {
		for k, s := range c.Stages {
			if s.N != 2 || s.MedianUS < 0 || s.P95US < s.MedianUS {
				t.Fatalf("%s %s: %+v", c.Name, k, s)
			}
		}
		if c.Stages["cold-total"].N != 2 || c.Stages["read+decode"].N != 2 || c.WithPreviewsBytes < c.WithoutPreviewsBytes {
			t.Fatalf("missing stages/size: %+v", c)
		}
		if c.packaged && (c.Stages["read+listing:no-images"].N != 2 || c.Stages["read+catalog:with-images"].N != 2) {
			t.Fatalf("missing presentation stages: %+v", c)
		}
	}
	if len(r.PreviewOptimization) != 2 {
		t.Fatal("missing optimization comparison")
	}
	for name, s := range r.PreviewOptimization {
		if s.FinalPackageBytes > s.OriginalPackageBytes || s.FinalPreviewBytes > s.OriginalPreviewBytes {
			t.Fatalf("%s: %+v", name, s)
		}
	}
}
