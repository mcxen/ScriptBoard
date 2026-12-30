package main

import (
	"os"
	"reflect"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/store"
	"testing"
)

func TestSBAUpgradeKeepsCanonicalConfigAcrossWindows(t *testing.T) {
	a := newTestApp(t)
	b, err := community.ReadSBADir(os.DirFS("../examples/sba/waterlog"))
	if err != nil {
		t.Fatal(err)
	}
	install := func() {
		raw, e := encodeComponentFile("local.sba", b)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.importWidgetZipBytes(raw); e != nil {
			t.Fatal(e)
		}
	}
	install()
	sc, ok := a.installedCommunityScript("waterlog-example")
	if !ok {
		t.Fatal("missing installed example")
	}
	next := a.store.Settings()
	next.UpdateComponent(sc, func(c *store.ComponentConfig) {
		c.Enabled = false
		c.Params = map[string]string{"unit": "mL"}
		c.Home.Visible = false
		size := 2
		c.Home.Size = &size
		c.MenuBar = store.MenuSurface{Visible: true, Mode: "menu", Order: 7}
		c.Dock = store.DockSurface{Slot: "right", Shortcut: true, ShortcutKey: "Alt+W"}
		c.Desktop = &store.DesktopSurface{Visible: true, Width: 413, Height: 298, Opacity: .77}
	})
	if !a.commitSurfaceSettings(next) {
		t.Fatal("config commit")
	}
	before := a.store.Settings().Config(sc)
	b.Detail.SBA.Manifest.Version = "1.2.0"
	install()
	updated, ok := a.installedCommunityScript("waterlog-example")
	if !ok || updated.ID != sc.ID {
		t.Fatal("replacement lost identity")
	}
	if after := a.store.Settings().Config(updated); !reflect.DeepEqual(before, after) {
		t.Fatalf("package update overwrote local settings: %#v", after)
	}
	if a.componentActive(updated) || !a.componentSurfaceOn(updated, "menubar") || !a.componentSurfaceOn(updated, "desktop") {
		t.Fatal("master/links drifted after import")
	}
}
