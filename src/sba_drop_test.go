package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/community"
)

func TestSBANativeWindowFileDropInstallsOnlyPackages(t *testing.T) {
	a := newTestApp(t)
	root := ui.NewTester(func() {
		el := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
		a.bindSBADrop(el)
		el.Children(func() { ui.Text("Drop target") })
	}, 380, 260)
	settle(root)
	dir := t.TempDir()
	mk := func(name, ver string) string {
		t.Helper()
		d := community.WidgetDetail{Manifest: community.Widget{ID: "drop-data", Name: "Dropped table", Kind: "table", Version: ver}, Source: `{"columns":["Day","Note"]}`}
		r, e := community.PackSBA(community.WidgetBundle{Detail: d})
		if e != nil {
			t.Fatal(e)
		}
		p := filepath.Join(dir, name)
		if e = os.WriteFile(p, r, 0600); e != nil {
			t.Fatal(e)
		}
		return p
	}
	one := mk("one.SBA", "1.0.0")
	two := mk("next.sba", "1.1.0")
	plain := mk("ignored.txt", "2.0.0")
	broken := filepath.Join(dir, "broken.sba")
	if e := os.WriteFile(broken, []byte("not an archive"), 0600); e != nil {
		t.Fatal(e)
	}
	if !root.DropFiles(ui.Point{X: 100, Y: 100}, one, one, plain, broken, two) {
		t.Fatal("native drop event did not reach target")
	}
	settle(root)
	got, ok := a.installedCommunityScript("drop-data")
	if !ok || got.CommunityVersion != "1.1.0" || got.SBAPrevious == "" || got.Table == nil {
		t.Fatalf("drop did not use regular install/update lifecycle: %+v", got)
	}
	all, _ := os.ReadDir(filepath.Join(filepath.Dir(a.store.Path()), "sba-packages"))
	if len(all) != 2 {
		t.Fatal("expected two retained package versions", len(all))
	}
	root.DropFiles(ui.Point{X: 100, Y: 100}, plain, broken)
	settle(root)
	again, _ := a.installedCommunityScript("drop-data")
	if again.SBAPackage != got.SBAPackage {
		t.Fatal("unsupported/broken drop changed current package")
	}
}
