package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func contextMenuRect(tt *ui.Tester) (float32, float32, bool) {
	for _, n := range tt.Access().Nodes {
		if n.Role == ui.RoleMenu {
			return float32(n.Bounds.X), float32(n.Bounds.Y), true
		}
	}
	return 0, 0, false
}

func TestContextMenusStayAtPointerAcrossBumps(t *testing.T) {
	setLang(langZH)
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t, "fx")
	seedOptionalBuiltin(t, a, "gold-kv")
	tt := ui.NewTester(a.view, 1440, 900)
	settle(tt)

	cases := []struct {
		name string
		at   ui.Point
		sig  func() *ui.Signal[bool]
	}{
		{
			name: "home canvas",
			at:   ui.Point{X: 1250, Y: 700},
			sig:  func() *ui.Signal[bool] { return a.contextMenuSignal("home:canvas", &a.homeCanvasMenu) },
		},
	}

	// Home card menu (right-click on the card's big readout or title element).
	var homeCardID string
	var cardRect ui.Rect
	for _, sc := range a.activeHomeScripts() {
		if r, found := tt.Find(a.scriptDisplayName(sc)); found && !sc.IsBar() {
			homeCardID = sc.ID
			cardRect = r
			break
		}
	}
	if homeCardID == "" {
		t.Fatal("home script card title not found")
	}
	cases = append(cases, struct {
		name string
		at   ui.Point
		sig  func() *ui.Signal[bool]
	}{"home card", ui.Point{X: cardRect.X + 5, Y: cardRect.Y + 5}, func() *ui.Signal[bool] {
		return a.contextMenuSignal("home-card:"+homeCardID, a.cardMenuOpen(homeCardID))
	}})

	v := a.set.HomeViews[0]
	tabRect, ok := tt.Find(homeViewTitle(v))
	if !ok {
		t.Fatal("view tab not found")
	}
	cases = append(cases, struct {
		name string
		at   ui.Point
		sig  func() *ui.Signal[bool]
	}{"view tab", tabRect.Center(), func() *ui.Signal[bool] {
		return a.contextMenuSignal("home-view-tab:"+v.ID, a.viewTabMenuOpen(v.ID))
	}})

	addRect, ok := tt.Find(tr("添加"))
	if !ok {
		t.Fatal("add button not found")
	}
	cases = append(cases, struct {
		name string
		at   ui.Point
		sig  func() *ui.Signal[bool]
	}{"home add ctx", addRect.Center(), func() *ui.Signal[bool] {
		return a.contextMenuSignal("home-add-ctx", &a.homeAddCtxOpen)
	}})

	for _, tc := range cases {
		tt.RightClickAt(tc.at)
		settle(tt)
		sig := tc.sig()
		if !sig.Peek() {
			t.Fatalf("[%s] signal not open after right-click", tc.name)
		}
		mx, my, found := contextMenuRect(tt)
		if !found {
			t.Fatalf("[%s] menu layer not found after right-click", tc.name)
		}
		// Near window edges MyGo flips the menu around the pointer; far from edges
		// it opens to the bottom-right. Either way it must anchor to the pointer,
		// never collapse to the window's (0,0) corner.
		if mx > tc.at.X+4 || my > tc.at.Y+4 || (tc.at.X < 1200 && tc.at.Y < 600 && (mx < tc.at.X-1 || my < tc.at.Y-1)) {
			t.Fatalf("[%s] menu opened away from pointer: menu=(%.0f,%.0f) pointer=(%.0f,%.0f)", tc.name, mx, my, tc.at.X, tc.at.Y)
		}
		if mx < 10 || my < 10 {
			t.Fatalf("[%s] menu degenerated to top-left corner: (%.0f,%.0f)", tc.name, mx, my)
		}

		// Trigger global rebuilds while the menu stays open.
		a.bump()
		settle(tt)
		mx2, my2, found2 := contextMenuRect(tt)
		if !found2 || mx2 != mx || my2 != my || !sig.Peek() {
			t.Fatalf("[%s] menu lost/moved after bump: before=(%.0f,%.0f) after=(%.0f,%.0f) found=%v open=%v", tc.name, mx, my, mx2, my2, found2, sig.Peek())
		}

		tt.Key(0, ui.KeyEscape)
		settle(tt)
		if _, _, foundEsc := contextMenuRect(tt); foundEsc || sig.Peek() {
			t.Fatalf("[%s] menu or signal still open after Escape: found=%v open=%v", tc.name, foundEsc, sig.Peek())
		}
	}

	// Editor page: canvas menu and card menu survive bumps at pointer position.
	a.router.Push("/edit")
	settle(tt)
	editorCases := []struct {
		name string
		at   ui.Point
		sig  func() *ui.Signal[bool]
	}{
		{"editor canvas", ui.Point{X: 1250, Y: 700}, func() *ui.Signal[bool] { return a.contextMenuSignal("edit:canvas", a.cardMenuOpen("edit:canvas")) }},
	}
	cardR, ok := tt.Find(tr("门市金价"))
	if !ok {
		t.Fatal("editor card not found")
	}
	editorCases = append(editorCases, struct {
		name string
		at   ui.Point
		sig  func() *ui.Signal[bool]
	}{"editor card", ui.Point{X: cardR.X + 20, Y: cardR.Y + 5}, func() *ui.Signal[bool] {
		return a.contextMenuSignal("edit:gold-kv", a.cardMenuOpen("edit:gold-kv"))
	}})
	for _, tc := range editorCases {
		tt.RightClickAt(tc.at)
		settle(tt)
		mx, my, found := contextMenuRect(tt)
		if !found || mx > tc.at.X+4 || my > tc.at.Y+4 {
			t.Fatalf("[%s] menu not at pointer: menu=(%.0f,%.0f) at=(%.0f,%.0f) found=%v", tc.name, mx, my, tc.at.X, tc.at.Y, found)
		}
		a.bump()
		settle(tt)
		mx2, my2, found2 := contextMenuRect(tt)
		if !found2 || mx2 != mx || my2 != my {
			t.Fatalf("[%s] menu moved after bump: before=(%.0f,%.0f) after=(%.0f,%.0f)", tc.name, mx, my, mx2, my2)
		}
		tt.Key(0, ui.KeyEscape)
		settle(tt)
	}
}
