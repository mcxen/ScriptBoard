// ScriptBoard is a small desktop app with three pages: home cards that draw
// curves from scripts, an editor for those scripts and their data, and
// settings. The scripts run in moejs; the interface is drawn by MyGo.
package main

import (
	"log"
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/mcpsvc"
	"scriptboard/src/internal/plugins"
	"scriptboard/src/internal/store"
)

func main() {
	tuneRuntimeMemory()
	dir, err := plugins.DefaultDataDir()
	if err != nil {
		log.Fatal(err)
	}
	// --mcp-stdio: serve MCP over stdio for a client that starts a program.
	// No window opens; the data folder is read and written directly.
	if len(os.Args) > 1 && os.Args[1] == "--mcp-stdio" {
		srv := mcpsvc.Server{RequireSBA: true, DataDir: dir, ReadOnly: func() bool {
			st, err := store.Open(dir)
			return err == nil && st.Settings().MCP.ReadOnly
		}}
		if err := srv.Serve(os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	forwardLinks := runtime.GOOS == "windows" || runtime.GOOS == "linux"
	if forwardLinks && !mygo.App.RequestSingleInstanceLock() {
		return
	}
	if err := registerSkinFonts(); err != nil {
		log.Printf("register UI fonts: %v", err)
	}
	a, err := newApp(dir, false)
	if err != nil {
		log.Fatal(err)
	}
	applyNativeThemeSource()
	// Looks for a signed release in the background shortly after launch, then
	// daily, and shows the release notes with Install / Later / Skip. Builds
	// that cannot update themselves (development builds, a package manager's
	// install) never check.
	mygo.Use(updater.New(updater.Options{}))
	mygo.App.OnSaveState(a.encodeAppState)
	mygo.App.SetOpenFileExtensions("sba")
	var pendingFiles []string
	mygo.App.OnOpenFile(func(p string) {
		if a.win == nil {
			pendingFiles = append(pendingFiles, p)
			return
		}
		a.installDroppedSBAs([]string{p})
	})
	var pendingLink string
	mygo.App.OnOpenURL(func(raw string) {
		if sharedWidgetID(raw) == "" {
			return
		}
		if a.win == nil {
			pendingLink = raw
			return
		}
		a.openWidgetLink(raw)
	})
	if forwardLinks {
		mygo.App.OnSecondInstance(func([]string, string) { a.showWindow() })
	}
	mygo.App.WhenReady(func() {
		if forwardLinks && !mygo.App.IsURLSchemeRegistered("scriptboard") {
			if err := mygo.App.RegisterURLScheme("scriptboard"); err != nil {
				log.Printf("register scriptboard links: %v", err)
			}
		}
		if data := mygo.App.RestoredState(); len(data) > 0 {
			a.restoreAppState(data)
		}
		applyUpdateSource(a.set.UpdateSource)
		w := mygo.NewWindow(framedOptions(mygo.WindowOptions{
			Title:     appName(),
			Width:     1180,
			Height:    760,
			MinWidth:  900,
			MinHeight: 480,
			Vibrancy:  mygo.VibrancySidebar,
			// Opens where the user left it last time.
			StateKey: "main",
			// The window shows the interface MyGo draws, not a web page.
			Content: ui.View(a.view),
		}))
		a.keepRunning(w)
		a.attach(w)
		if len(pendingFiles) != 0 {
			a.installDroppedSBAs(pendingFiles)
			pendingFiles = nil
		}
		if pendingLink != "" {
			a.openWidgetLink(pendingLink)
			pendingLink = ""
		}
		if os.Getenv("SCRIPTBOARD_FLYOUT_STRESS") != "" {
			go func() {
				for i := 0; i < 20; i++ {
					time.Sleep(900 * time.Millisecond)
					a.post(func() {
						if t := a.barTrays["douban-daily-poster"]; t != nil {
							a.toggleBarFlyout("douban-daily-poster", t)
						}
					})
				}
			}()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
