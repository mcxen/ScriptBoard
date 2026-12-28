package barui

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
)

// Exercise real .bar parsing, snapshot-scoped actions, popover hit testing and
// the same viewport renderer used by both desktop hosts, without OS windows.
func TestFieldAtlasFloatingDetailIcons(t *testing.T) {
	// The fallback renderer must use the same vector symbols as the native
	// app: a missing fallback once left a blank action in this toolbar.
	for _, name := range []string{"chevron-up", "chevron-down", "arrow-right", "x", "map-pin"} {
		if DefaultIcon(name) == nil {
			t.Errorf("missing fallback icon %s", name)
		}
	}
}

func TestFieldAtlasFloatingDetail(t *testing.T) {
	src, err := os.ReadFile("../../../docs/examples/field-atlas.bar")
	if err != nil {
		t.Fatal(err)
	}
	sp, err := bar.Parse(string(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		w, h float32
		dark bool
	}{{"dark", 860, 500, true}, {"light-narrow", 320, 360, false}} {
		t.Run(tc.name, func(t *testing.T) {
			inst, err := bar.NewInstance(sp, bar.Options{DataDir: t.TempDir(), Lang: "en"})
			if err != nil {
				t.Fatal(err)
			}
			defer inst.Close()
			if snap := inst.Snapshot(); snap.DetailChrome == nil || snap.DetailChrome.Floating == nil {
				t.Fatalf("missing floating slot: %+v", snap)
			}
			rev := ui.NewSignal(0)
			op := ui.NewSignal(false)
			closedWindow := false
			tt := ui.NewTester(func() {
				th := ThemeFor(tc.dark, false)
				root := ui.Column().Style(s.Position(s.Relative), s.Width(s.Fill), s.Height(s.Fill), s.Background(th.Surface))
				root.OverlayShortcut(0, ui.KeyEscape, func() { closedWindow = true })
				root.Children(func() {
					ui.Dynamic(func() {
						_ = rev.Get()
						snap := inst.Snapshot()
						opt := RenderOptions{Width: tc.w, IconLookup: DefaultIcon, Lang: "en", PopoverState: func(string) *ui.Signal[bool] { return op }, OnActionArg: func(id string, v any) {
							if _, ok := inst.InvokeActionSyncWithArg(id, v, 3*time.Second); !ok {
								t.Errorf("action failed: %v", id)
							}
							rev.Set(rev.Peek() + 1)
						}}
						RenderNode(snap.Detail, th, opt)
						RenderDetailFloating(snap.DetailChrome.Floating, th, opt, tc.w, tc.h, false)
					})
				})
			}, tc.w, tc.h)
			tt.SetDark(tc.dark)
			tt.SetReduceMotion(true)
			settle := func() { tt.Frame(); tt.Frame() }
			settle()
			find := func(name string) ui.Rect {
				t.Helper()
				r, ok := tt.Find(name)
				if !ok {
					t.Fatalf("missing %s (%v)", name, tt.Texts())
				}
				return r
			}
			click := func(name string) {
				t.Helper()
				if err := tt.Click(name); err != nil {
					t.Fatalf("click %s: %v; %v", name, err, tt.Texts())
				}
				settle()
			}
			save := func(state string) {
				t.Helper()
				if dir := os.Getenv("FLOATING_PREVIEW_DIR"); dir != "" {
					tt.MoveTo(ui.Point{X: 2, Y: tc.h - 2})
					settle()
					p, err := os.Create(filepath.Join(dir, tc.name+"-"+state+".png"))
					if err != nil {
						t.Fatal(err)
					}
					if err := png.Encode(p, tt.Image()); err != nil {
						t.Error(err)
					}
					if err := p.Close(); err != nil {
						t.Error(err)
					}
				}
			}
			canvas := find("Station atlas")
			anchor := find("Stations")
			action := find("Next station")
			if action.W < 34 || action.H < 34 || action.X < anchor.X+anchor.W || action.X+action.W > tc.w || action.Y < 0 {
				t.Fatalf("action hit target outside toolbar or undersized: %v, toolbar %v", action, anchor)
			}
			save("collapsed")
			click("Stations")
			r := find("Kent Ridge")
			if r.Y < anchor.Y || r.X < 0 || r.X+r.W > tc.w+1 {
				t.Fatalf("menu outside viewport: %+v", r)
			}
			rev.Set(1)
			settle()
			find("Kent Ridge")
			save("menu")
			tt.ClickAt(ui.Point{X: 2, Y: tc.h - 2})
			settle()
			if op.Peek() {
				t.Fatal("outside press did not dismiss menu")
			}
			click("Stations")
			tt.Key(0, ui.KeyEscape)
			settle()
			if op.Peek() || closedWindow {
				t.Fatal("Escape dismissed window rather than list")
			}
			if err := tt.Focus("Stations"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			settle()
			find("Kent Ridge")
			if err := tt.Focus("Kent Ridge"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			settle()
			if op.Peek() {
				t.Fatal("menu still open after selection")
			}
			find("27.6 °C")
			closeButton := find("Close station")
			if closeButton.W < 30 || closeButton.H < 30 || closeButton.X+closeButton.W > tc.w {
				t.Fatalf("close target undersized or outside viewport: %v", closeButton)
			}
			if now := find("Station atlas"); now != canvas {
				t.Fatalf("canvas reflow: %v vs %v", now, canvas)
			}
			if now := find("Stations"); now != anchor {
				t.Fatalf("anchor moved: %v vs %v", now, anchor)
			}
			save("inspector")
			click("Position")
			find("1.3°, 103.78°")
			click("Stations")
			if strings.Contains(strings.Join(tt.Texts(), "|"), "OFFLINE SAMPLE") {
				t.Fatal("inspector not hidden behind list")
			}
			tt.Key(0, ui.KeyEscape)
			settle()
			find("1.3°, 103.78°")
			tt.Key(0, ui.KeyEscape)
			settle()
			if inst.Snapshot().DetailChrome.Floating.Inspector != nil || closedWindow {
				t.Fatal("Escape did not close only inspector")
			}
			find("Stations")
			click("Stations")
			click("West Lake")
			click("Close station")
			if inst.Snapshot().DetailChrome.Floating.Inspector != nil {
				t.Fatal("close did not clear inspector")
			}
			click("Next station")
			find("18.4 °C")
			if op.Peek() {
				t.Fatal("trailing action toggled menu")
			}
		})
	}
}

// Exercise real frames using MyGo's fake monotonic clock (16 ms per Frame),
// not sleep or wall-time sampling. Verify pixels, active input and canvas
// bounds independently: animation must never keep a retired layer clickable.
func TestFieldAtlasFloatingDetailMotion(t *testing.T) {
	source, err := os.ReadFile("../../../docs/examples/field-atlas.bar")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := bar.Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name          string
		w, h          float32
		dark, reduced bool
	}{
		{"dark-motion", 860, 500, true, false},
		{"light-narrow-motion", 320, 360, false, false},
		{"dark-reduced", 860, 500, true, true},
		{"light-narrow-reduced", 320, 360, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inst, err := bar.NewInstance(spec, bar.Options{DataDir: t.TempDir(), Lang: "en"})
			if err != nil {
				t.Fatal(err)
			}
			defer inst.Close()
			rev := ui.NewSignal(0)
			focus := &FieldFocus{}
			open := ui.NewSignal(false)
			windowClosed := false
			tt := ui.NewTester(func() {
				th := ThemeFor(tc.dark, false)
				root := ui.Column().Style(s.Position(s.Relative), s.Width(s.Fill), s.Height(s.Fill), s.Background(th.Surface))
				root.OverlayShortcut(0, ui.KeyEscape, func() { windowClosed = true })
				root.Children(func() {
					ui.Dynamic(func() {
						_ = rev.Get()
						snap := inst.Snapshot()
						opts := RenderOptions{Width: tc.w, Lang: "en", IconLookup: DefaultIcon, FieldFocus: focus, PopoverState: func(string) *ui.Signal[bool] { return open }, OnActionArg: func(id string, v any) {
							if _, ok := inst.InvokeActionSyncWithArg(id, v, 3*time.Second); !ok {
								t.Errorf("action %s failed", id)
							}
							rev.Set(rev.Peek() + 1)
						}}
						RenderNode(snap.Detail, th, opts)
						RenderDetailFloating(snap.DetailChrome.Floating, th, opts, tc.w, tc.h, false)
					})
				})
			}, tc.w, tc.h)
			tt.SetDark(tc.dark)
			tt.SetReduceMotion(tc.reduced)
			tt.Advance(250 * time.Millisecond)
			rect := func(name string) ui.Rect {
				t.Helper()
				r, ok := tt.Find(name)
				if !ok {
					t.Fatalf("missing %s in %v", name, tt.Texts())
				}
				return r
			}
			has := func(name string) bool { _, ok := tt.Find(name); return ok }
			settle := func() { tt.Advance(220 * time.Millisecond) }
			click := func(name string) {
				t.Helper()
				if err := tt.Click(name); err != nil {
					t.Fatal(err)
				}
			}
			canvas, anchor := rect("Station atlas"), rect("Stations")
			stable := func() {
				t.Helper()
				if rect("Station atlas") != canvas || rect("Stations") != anchor {
					t.Fatal("canvas or toolbar reflow")
				}
			}
			// Sample a wide painted area clear of the toolbar, where the
			// menu surface and its text cover the background.
			crop := func() []byte {
				im := tt.Image()
				var px []byte
				x1 := int(tc.w) - 260
				if x1 < 0 {
					x1 = 0
				}
				for y := 80; y < 190; y++ {
					for x := x1; x < int(tc.w)-20; x++ {
						p := im.RGBAAt(x, y)
						px = append(px, p.R, p.G, p.B)
					}
				}
				return px
			}
			pixelDistance := func(a, b []byte) int {
				d := 0
				for i, v := range a {
					x := int(v) - int(b[i])
					if x < 0 {
						x = -x
					}
					d += x
				}
				return d
			}
			frame := func(label string) {
				if dir := os.Getenv("FLOATING_MOTION_DIR"); dir != "" && !tc.reduced {
					f, err := os.Create(filepath.Join(dir, tc.name+"-"+label+".png"))
					if err != nil {
						t.Fatal(err)
					}
					if err = png.Encode(f, tt.Image()); err != nil {
						t.Fatal(err)
					}
					f.Close()
				}
			}
			baseline := crop()
			if err := tt.Focus("Stations"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			early := crop()
			frame("01-enter-first")
			tt.Frame()
			tt.Frame()
			tt.Frame()
			mid := crop()
			frame("02-enter-plus48ms")
			settle()
			final := crop()
			frame("03-enter-settled")
			d0, d1, d2 := pixelDistance(baseline, early), pixelDistance(baseline, mid), pixelDistance(baseline, final)
			t.Logf("list entrance: RGB pixel distance first=%d +48ms=%d settled=%d", d0, d1, d2)
			if tc.reduced {
				if d0 != d2 || d1 != d2 {
					t.Fatalf("reduced motion still animates menu: %d %d %d", d0, d1, d2)
				}
			} else if !(d0 < d1 && d1 < d2) {
				t.Fatalf("menu entrance lacks intermediate real rendered frames")
			}
			if !has("Kent Ridge") || !open.Peek() {
				t.Fatal("menu not active")
			}
			stable()

			// A refresh while visible must not replay the presence motion.
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			if d := pixelDistance(crop(), final); d != 0 {
				t.Errorf("visible menu flashed on refresh (distance %d)", d)
			}
			settle()
			if err := tt.Focus("Kent Ridge"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEscape)
			closing := crop()
			frame("04-exit-first")
			t.Logf("list exit first frame distance to closed=%d", pixelDistance(closing, baseline))
			if has("Kent Ridge") || open.Peek() || windowClosed {
				t.Fatal("retiring menu remained active or Escape closed window")
			}
			if !tt.Focused("Stations") {
				t.Errorf("focus not restored to toolbar after Escape")
			}
			settle()
			if tc.reduced {
				if pixelDistance(closing, baseline) != 0 {
					t.Error("reduced motion exit not immediate")
				}
			} else if pixelDistance(closing, baseline) == 0 {
				t.Error("exit snapped without intermediate frame")
			}
			if d := pixelDistance(crop(), baseline); d != 0 {
				t.Errorf("exit leaves pixels in canvas: %d", d)
			}
			stable()

			// Reopen, refresh during entrance and immediately select a row.
			tt.Key(0, ui.KeyEnter)
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			if !has("Kent Ridge") {
				t.Fatal("refresh lost entering list")
			}
			if err := tt.Focus("Kent Ridge"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			selectionFirst := crop()
			frame("05-selection-first")
			if open.Peek() || has("West Lake") || !has("27.6 °C") {
				t.Fatal("selection left two active panels or no inspector")
			}
			tt.Frame()
			tt.Frame()
			tt.Frame()
			selectionMid := crop()
			frame("06-selection-plus48ms")
			settle()
			selectionFinal := crop()
			a, b := pixelDistance(selectionFirst, selectionFinal), pixelDistance(selectionMid, selectionFinal)
			t.Logf("list→inspector: distance to settled first=%d +48ms=%d", a, b)
			if tc.reduced {
				if a != 0 || b != 0 {
					t.Errorf("reduced selection animates %d %d", a, b)
				}
			} else if !(a > b && b > 0) {
				t.Errorf("selection lacks progressively settling frames %d %d", a, b)
			}
			frame("07-inspector-settled")
			if !tt.Focused("Stations") {
				t.Errorf("selection did not focus toolbar")
			}
			stable()
			// Multiple fast toggles, with the inspector returning after list dismissal.
			for i := 0; i < 6; i++ {
				open.Set(i%2 == 0)
				tt.Frame()
				rev.Set(rev.Peek() + 1)
				tt.Frame()
				if has("West Lake") == has("27.6 °C") {
					t.Fatalf("both or neither panel active on toggle %d", i)
				}
			}
			settle()
			if !has("27.6 °C") || open.Peek() {
				t.Fatal("rapid transitions selected the wrong final state")
			}
			click("Close station")
			inspectorExit := crop()
			frame("08-close-inspector-first")
			if has("27.6 °C") || windowClosed {
				t.Fatal("close failed to retire inspector")
			}
			settle()
			closed := crop()
			d := pixelDistance(inspectorExit, closed)
			t.Logf("inspector exit first frame distance to closed=%d", d)
			if tc.reduced && d != 0 || !tc.reduced && d == 0 {
				t.Errorf("unexpected inspector exit pixels %d", d)
			}
			frame("09-collapsed")
			if !tt.Focused("Stations") {
				t.Errorf("close did not focus toolbar")
			}
			stable()
			// Escape dismisses the newly opened list, then only the inspector.
			click("Stations")
			settle()
			click("West Lake")
			settle()
			if !has("18.4 °C") {
				t.Fatal("second selection failed")
			}
			tt.Key(0, ui.KeyEscape)
			settle()
			if has("18.4 °C") || windowClosed {
				t.Fatal("Escape closed window instead of inspector")
			}
			if !tt.Focused("Stations") {
				t.Errorf("inspector Escape did not focus toolbar")
			}
			stable()
		})
	}
}

// Very short windows with a bottom dock must keep long content local to
// the overlay. Both the list and card remain independently scrollable.
func TestFieldAtlasFloatingDetailBoundedScroll(t *testing.T) {
	open := ui.NewSignal(false)
	ss := ui.NewScrollState()
	var items []any
	var blocks []*bar.Node
	for i := 0; i < 18; i++ {
		items = append(items, map[string]any{"id": fmt.Sprint(i), "label": fmt.Sprintf("Row %02d", i), "subtitle": "Long station name that may need ellipsis"})
		blocks = append(blocks, &bar.Node{Type: "Text", Text: fmt.Sprintf("Reading %02d", i), Props: map[string]any{"minHeight": float64(40)}})
	}
	spec := &bar.FloatingDetailSpec{Title: "Stations", Key: "long-list", Width: 272, Menu: &bar.Node{Type: "Menu", Props: map[string]any{"items": items}, OnChangeID: "select"}, Inspector: &bar.Node{Type: "Column", Props: map[string]any{"fillWidth": true, "gap": float64(8)}, Children: blocks}}
	var chosen any
	dockClicks := 0
	tt := ui.NewTester(func() {
		th := ThemeFor(true, false)
		ui.Column().Style(s.Position(s.Relative), s.Width(s.Fill), s.Height(s.Fill), s.Background(th.Surface)).Children(func() {
			ui.Button("Bottom dock").Style(s.Position(s.Absolute), s.Bottom(8), s.Right(12), s.Width(120), s.Height(38)).OnClick(func() { dockClicks++ })
			RenderDetailFloating(spec, th, RenderOptions{Width: 320, PopoverState: func(string) *ui.Signal[bool] { return open }, ScrollState: func(string) *ui.ScrollState { return ss }, OnActionArg: func(_ string, arg any) { chosen = arg }}, 320, 220, true)
		})
	}, 320, 220)
	tt.SetReduceMotion(true)
	tt.Advance(220 * time.Millisecond)
	if ss.MaxY() <= 100 {
		t.Fatalf("inspector is not constrained: maxY=%v", ss.MaxY())
	}
	ss.ScrollTo(0, ss.MaxY())
	tt.Frame()
	tt.Frame()
	if r, ok := tt.Find("Reading 17"); !ok || r.Y+r.H > 156 {
		t.Fatalf("last reading outside bounded inspector: %+v", r)
	}
	if err := tt.Click("Bottom dock"); err != nil {
		t.Fatal(err)
	}
	if dockClicks != 1 {
		t.Fatal("inspector overlaps the dock")
	}
	open.Set(true)
	tt.Advance(220 * time.Millisecond)
	tt.Scroll(ui.Point{X: 180, Y: 100}, 0, 5000)
	tt.Advance(220 * time.Millisecond)
	if r, ok := tt.Find("Row 17"); !ok || r.Y+r.H > 156 {
		t.Fatalf("last row outside bounded dropdown: %+v", r)
	}
	if err := tt.Click("Row 17"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(220 * time.Millisecond)
	if chosen != "17" || open.Peek() {
		t.Fatalf("last row not selectable: %v", chosen)
	}
	if err := tt.Click("Bottom dock"); err != nil {
		t.Fatal(err)
	}
	if dockClicks != 2 {
		t.Fatal("inspector overlaps dock after selection")
	}
}
