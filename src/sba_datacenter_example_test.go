package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/fabric"
)

func TestSBADataCenterReadoutPublishedExample(t *testing.T) {
	a := newTestApp(t)
	b, e := community.ReadSBADir(os.DirFS("../examples/sba/data-center-readout"))
	if e != nil {
		t.Fatal(e)
	}
	raw, e := community.PackSBA(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.importWidgetZipBytes(raw); e != nil {
		t.Fatal(e)
	}
	sc, ok := a.installedCommunityScript("readout-example")
	if !ok {
		t.Fatal("readout not installed")
	}
	_, s, _, e := bar.CheckRender(sc.Source, "en")
	if e != nil || s.Tray == nil || s.Tray.Title != "30" {
		t.Fatal("published demo did not show total 30", e)
	}
	svc := fabric.NewService(fabric.Options{DataDir: a.dataDir, Store: a.store, Cache: a.cache, Now: a.now})
	out, e := svc.Invoke(context.Background(), "readout-example", "total.v1", map[string]any{"items": []int{10, 20}}, fabric.InvokeOptions{SkipTrace: true})
	if e != nil || out.Error != nil {
		t.Fatal("local Data Center call failed", e, out.Error)
	}
	j, _ := json.Marshal(out.Data)
	if string(j) != `{"amount":30}` {
		t.Fatalf("wrong result: %s", j)
	}
}
