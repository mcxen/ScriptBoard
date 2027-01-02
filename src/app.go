package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/cache"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/feed"
	"scriptboard/src/internal/spec"
	"scriptboard/src/internal/store"
)

// app is the state of the window. Its view builds the pages from it on the
// main thread. Scripts run off the main thread and post their results back
// with post, so the view never waits for the network.
type app struct {
	boardStatus      boardStatusState
	actionRunner     ActionRunner
	fabricFormDrafts map[string]map[string]string
	fabricJSONMode   map[string]bool
	tileSettings     map[string]bool
	stage            componentEditorStage
	monitor          monitorUI
	rev              *ui.Signal[uint64] // reactive revision bumped on state changes
	// barRev is the global revision of .bar surfaces (explicit refreshes,
	// settings/offline changes, imports/deletes). barItemRevs tracks updates
	// per component ID so a component's background refresh only wakes its own
	// flyout/preview, and barAnyRev wakes multi-component surfaces (rail, floating bar).
	barRev        *ui.Signal[uint64]
	barAnyRev     *ui.Signal[uint64]
	barItemRevs   map[string]*ui.Signal[uint64]
	notifications notificationState
	win           *mygo.Window // nil in tests, where runs happen inline
	// bars are the icons of the cards in the menu bar, by script ID, and barSig
	// what each shows, so that an unchanged icon is not drawn again.
	bars   map[string]*mygo.Tray
	barSig map[string]string
	// appTray is the minimal app tray icon kept while the main window is closed/hidden.
	appTray *mygo.Tray
	// mainHidden tracks whether the main window is dismissed to background tray mode.
	mainHidden bool
	// quitting is set once the app quits, so that the window really closes.
	quitting bool
	// live is the state of the cards whose sources are asked for again (live_app.go).
	live liveState
	// shown is what each run key last showed, kept when the run is dropped to run
	// again, so that its card keeps it meanwhile (see startState).
	shown          map[string]engine.Result
	dynamicOptions sync.Map
	// settingsWin is the settings window, while it is open (settings_window.go).
	settingsWin *mygo.Window
	// detailWins holds standalone component detail windows opened from the menu bar
	// so viewing details never forces the main window open.
	detailWins map[string]*mygo.Window
	// detailWinOpen mirrors detailWins for reads from bar runtime callbacks, which
	// run off the UI thread and need a synchronous answer (see OnDetailParams).
	detailWinOpenMu sync.Mutex
	detailWinOpen   map[string]bool
	// openSettingsHook, when non-nil in tests, intercepts opening the separate
	// settings window so tests can assert desktop clicks do not route in-window.
	openSettingsHook func()
	// openDetailHook, when non-nil in tests, intercepts opening a standalone
	// detail window from menu bar actions.
	openDetailHook func(id string)
	router         *ui.Router
	store          *store.Store
	dataDir        string // the folder of data.json; plugins and icons live under it
	// cache keeps the responses of the sources, their history and the last
	// result of each card, for offline use and for opening quickly.
	cache *cache.Store
	// forced holds the scripts whose next run must ask the network again.
	forced map[string]bool
	// pluginNote says what could not be loaded from the plugin folder.
	pluginNote string
	client     *http.Client
	now        func() time.Time

	// runs holds the latest run of each card and of the editor's draft. A run
	// is keyed by script ID, then by the values of its dimensions, as
	// "id|range=30|period=1"; the draft uses draftKey. Main thread only.
	runs           map[string]*runState
	metas          map[string]metaEntry         // compiled meta of each script, by ID and source
	dims           map[string][]int             // selected option of each dimension, by key
	styles         map[string]string            // chart style chosen for each script, by ID
	sels           map[string]*int              // chart selection, by chart key; -1 is none
	pinnedSels     map[string]*int              // pinned chart index per full-view key; -1 when unpinned
	hiddenSeries   map[string]map[int]bool      // hidden series indices per script ID for interactive legends
	checkOverrides map[string]map[int]bool      // interactive local checklist toggle overrides per script
	tableViews     map[string]*tableWidgetState // per-view sort/search state for table widgets
	bentoViews     map[string]*bentoViewState   // per-view interactive state for bento widgets
	fullModes      map[string]int               // full-view mode per script: 0 visual, 1 table, 2 raw
	scrolls        map[string]*ui.ScrollState   // persistent scroll offsets across retained UI rebuilds

	width    float32 // width of the window, from the last frame
	height   float32 // height of the window, from the last frame
	big      bool    // 大图: the full-screen chart takes the whole window
	compact  bool    // the phone layout is showing
	cardSize int     // 0 small, 1 medium, 2 large

	// Editor.
	editorID          string
	editorRouteID     string
	editorLastRoute   string
	editorSearch      string
	editorKind        int // 0: all, 1: card, 2: table, 3: panel, 4: data, 5: SBA
	editorRailWidth   float32
	editorFormPercent float32
	createOpen        bool
	createGroup       int
	sbaMetaCache      map[string]community.SBAContent
	draft             store.Script
	editorBase        store.Script
	tablePage         int    // the page of rows the table editor shows
	tableAppend       int    // an import: 0 replaces the rows, 1 joins them
	tableCols         bool   // the phone editor shows the columns to edit
	tableFilter       string // live row filter in the table editor
	tableSortCol      int    // sorted column in the table editor (-1 none)
	tableSortDesc     bool   // sort direction in the table editor
	editTab           int    // the phone editor: 0 visual, 1 source, 2 preview (table: 0 table, 1 preview)
	editMode          int    // the desktop script editor: 0 visual config, 1 source
	barDetailTab      int    // .bar component detail tab: 0 settings, 1 source
	visual            visualEditor
	status            string // one line of feedback: saved, recorded, errors

	// Quick entry on the home cards: the value typed for each input, and the
	// last line of feedback.
	quick         map[string]*float64
	quickText     map[string]*ui.Signal[string]
	refreshing    map[string]bool // scripts whose refresh is running
	refreshStates map[string]refreshState
	refreshGen    uint64
	quickNote     string

	// Import and export of scripts, shown under the draft: panel is "",
	// "import" or "export".
	panel        string
	transferText string
	transferErr  string

	// Settings. set is the working copy; high-frequency changes coalesce onto disk.
	set                store.Settings
	settingsFlushMu    sync.Mutex
	settingsFlushTimer *time.Timer
	settingsDirty      bool
	settingsTab        string // active left-sidebar tab key in the settings UI
	langIdx            int    // the language row of the settings: 0 auto, 1 中文, 2 English
	skinIdx            int    // the appearance row of the settings: 0 default, 1 Mac OS 9
	// cardMenus are the open states of the cards' right-click menus, by script.
	cardMenus       map[string]*bool
	ctxMenuSigs     map[string]*ui.Signal[bool]
	editorGroupSigs map[string]*ui.Signal[bool]
	themeIdx        int  // the light and dark row of the settings: 0 system, 1 light, 2 dark
	lastDark        bool // resolved dark mode from the most recent rendered frame

	// The home page in edit mode: whether it is on, the card being resized, the
	// columns and the width of one column, and the cards in the order shown.
	editing          bool
	scalePopoverOpen bool
	homePreviewID      string
	fullSwitcherOpen   bool
	editorSwitcherOpen bool
	discardOpen        bool
	discardKind        string // "", "nav", "tpl"
	discardTarget      string
	homeImportOpen     bool
	homeImportText   string
	homeImportErr    string
	rz               *resize
	cols             int
	unit             float32
	homeIDs          []string
	homeLayout       homeLayoutCache
	cardRenderedH    map[string]float32
	viewEdit         homeViewEditor
	// confirmReset is the script whose reset button was clicked once.
	confirmReset string
	// aboutOpen is whether the full view shows a script's details.
	aboutOpen bool
	// The newest Android release, as found by the last check (apk_update.go).
	apkRel     *apkRelease
	apkBusy    bool
	apkChecked bool
	apkErr     string
	// The decoded pictures, by their copy's path, and the carousel's place per
	// script (images_ui.go).
	bitmaps       map[string]*ui.Bitmap
	bitmapOrder   []string
	bitmapBytes   int64
	bitmapLoading map[string]*ui.Signal[bool]
	carouselIdx   map[string]*ui.Signal[int]

	// AI usage: the reports kept for a moment, the forms in the settings, and
	// the folder of Claude Code logs (empty is the default one; tests set it).
	usage      usageCache
	usageForms map[string]*usageForm
	usageDir   string

	// Network probe cache, HTTP client (with system proxy awareness), and test hook.
	netProbe   netProbeCache
	probeHTTP  *http.Client
	netProbeFn func(context.Context, engine.NetProbeConfig, bool) map[string]any

	// The MCP server and what its settings rows show.
	mcp       mcpRunner
	mcpPort   string
	mcpPublic string
	mcpNote   string

	// SB Data Fabric local data plane & routing gateway.
	fabricSvc         *fabric.Service
	fabricSrv         fabricRunner
	fabricPort        string
	fabricNote        string
	barStageMode      map[string]int    // per component ID: 0 = visual preview, 1 = data fabric
	fabricStageOp     map[string]string // per component ID: active inspected operation
	fabricBrowse      map[fabricBrowseKey]*fabricBrowseState
	fabricStageBusy   map[string]bool // per component.op: async invoke running
	fabricCapCache    map[string]fabricCapEntry
	editorPreviewData bool // in /edit/{id} for dual components: false=visual, true=data

	// Data sources: the samples of each source, the runner that takes them and
	// the form that adds a source.
	samples  *feed.Store
	runner   *feed.Runner
	feedForm feedForm

	// Command tasks: shell/CLI specs, runner, and persistent execution history.
	cmdHistory *cmdrun.HistoryStore
	cmdRunner  *cmdrun.Runner
	cmdForm    cmdForm

	// Unified Credential Provider (Keychain AES vault + WebView/Browser/Ego-CDP/Manual).
	credMgr        *cred.Manager
	credForm       credForm
	credBrowserURL map[string]string
	credLoginHook  func(context.Context, cred.Spec) (cred.SecretPayload, error)

	// Community: open GitHub-backed widget marketplace state.
	comm commState

	// Unified non-intrusive toast queue (drained in view/settingsView).
	pendingToasts []ui.Toast

	// .bar component runtime, shared warm pool, menu bar flyouts, and Component Studio state.
	barInsts              map[string]*bar.Instance
	barCachedSnaps        map[string]cachedBarSnap
	barLastTouched        map[string]time.Time
	barInactiveSince      map[string]time.Time
	pausedBarTitles       map[string]string
	barDraftInst          *bar.Instance
	barSpecs              map[string]bar.Spec
	barTrays              map[string]*mygo.Tray
	barTraySig            map[string]string
	barFlyoutHeightCache  map[string]int
	barTrayIconSig        map[string]string
	barFlyouts            map[string]*mygo.Window
	barFlyoutActive       map[string]bool
	barFlyoutClosedAt     map[string]time.Time
	barRefreshWaitSeq     map[string]uint64
	barPreviewTheme       int
	barSearch             string
	barSelectedID         string
	barCatOpen            map[string]*bool
	barRailWidth          float32
	barStagePercent       float32
	barPlacementsMoreOpen bool
	barSourceOpen         bool
	barDebugOpen          bool
	barMoreOpen           bool
	deleteConfirmID       string
	deleteOpen            bool
	barInputDrafts        map[string]map[string]string
	inputDrafts           map[string]*inputDraft
	pendingParams         sync.Map            // component ID -> transient provider update, never persisted
	scheduleParamIdle     func(func()) func() // deterministic provider-coalescing clock in tests
	barFieldFocus         map[string]*barui.FieldFocus
	barChartStates        map[string]*barui.ChartState
	barGalleryStates      map[string]*barui.GalleryState
	barSplitStates        map[string]*ui.Signal[float32]
	barViewStates         map[string]*ui.Signal[string]
	barSelectionStates    map[string]*ui.Signal[string]
	barPopoverStates      map[string]*ui.Signal[bool]
	barCookieOpen         bool
	barCookieOwner        string
	barCookieURL          string
	barCookieInput        string
	barCookieNote         string
	floatingBarWin          *mygo.Window
	floatingBarState        floatingBarState
	floatingBarBounds       mygo.Rectangle
	floatingBarDisplayOff   func()
	floatingBarMoveTimer    *time.Timer
	floatingBarFlyoutID     *ui.Signal[string]
	desktopWins           map[string]*mygo.Window
	desktopWinSig         map[string]string

	// First-run onboarding (/welcome) and AI Agent MCP guide overlay.
	welcomeStep        int
	welcomeSelected    map[string]bool
	agentGuideOpen     bool
	agentGuideScenario int

	// Mobile-specific UI & device state.
	homeRefresh      *ui.Signal[bool]
	fullRefresh      *ui.Signal[bool]
	fullRefreshID    string
	commRefresh      *ui.Signal[bool]
	sheetOpen        bool
	sheetScriptID    string
	galleryZoom      *ui.Signal[mobile.Zoom]
	galleryZoomKey   string
	lastBarStyle     mygo.BarStyle
	shareFn          func(mygo.ShareOptions) error
	paused           atomic.Bool
	sched            *componentScheduler
	routeMountSeq    uint64
	routeLatestMount map[string]uint64
	hideTrimMu       sync.Mutex
	hideTrimTimer    *time.Timer
	headlessMu       sync.Mutex
	headlessClosed   bool
	headlessPosts    []func()
	revMounted       atomic.Bool
}

var onHeadlessMount func(*app)

type runState struct {
	finished time.Time
	loading  bool
	// old: res is the result saved from an earlier run, shown until the
	// run that is under way gives a new one.
	old bool
	// updating: the run that gives the new result has not finished.
	updating bool
	res      engine.Result
	err      error
}

type metaEntry struct {
	lang     string
	source   string
	meta     engine.Meta
	resolved spec.Resolved
	err      error
}

const draftKey = "draft"

// compactWidth is the window width below which the pages use the phone
// layout: a bottom bar in place of the sidebar, and cards stacked.
const compactWidth = 640

// sidebarWidth is the width of the sidebar on a wide window; railWidth is the
// width of the sidebar folded into its rail of icons (notes' 46).
const (
	sidebarWidth = 232
	railWidth    = 46
)

// sidebarW is the width the sidebar takes now: the full sidebar, or the rail.
func (a *app) sidebarW() float32 {
	if a.set.SidebarCollapsed {
		return railWidth
	}
	return sidebarWidth
}

// newApp opens the data in dir. offline makes every run use sample data, with
// no network requests.
func newApp(dir string, offline bool) (*app, error) {
	st, err := store.Open(dir)
	if err != nil {
		return nil, err
	}
	a := &app{
		rev:               ui.NewSignal(uint64(0)),
		homeRefresh:       ui.NewSignal(false),
		fullRefresh:       ui.NewSignal(false),
		commRefresh:       ui.NewSignal(false),
		galleryZoom:       ui.NewSignal(mobile.Zoom{Scale: 1}),
		router:            ui.NewRouter("/"),
		store:             st,
		client:            &http.Client{Timeout: 10 * time.Second},
		now:               time.Now,
		runs:              map[string]*runState{},
		metas:             map[string]metaEntry{},
		dims:              map[string][]int{},
		styles:            map[string]string{},
		quick:             map[string]*float64{},
		refreshing:        map[string]bool{},
		refreshStates:     map[string]refreshState{},
		usageForms:        map[string]*usageForm{},
		sels:              map[string]*int{},
		scrolls:           map[string]*ui.ScrollState{},
		cardSize:          1, // medium cards to start with
		ctxMenuSigs:       map[string]*ui.Signal[bool]{},
		editorGroupSigs:   map[string]*ui.Signal[bool]{},
		fabricStageBusy:   map[string]bool{},
		fabricFormDrafts:  map[string]map[string]string{},
		fabricJSONMode:    map[string]bool{},
		tileSettings:      map[string]bool{},
		barInsts:          map[string]*bar.Instance{},
		barSpecs:          map[string]bar.Spec{},
		barTrays:          map[string]*mygo.Tray{},
		barTraySig:        map[string]string{},
		barTrayIconSig:    map[string]string{},
		barFlyouts:        map[string]*mygo.Window{},
		barFlyoutActive:   map[string]bool{},
		barFlyoutClosedAt: map[string]time.Time{},
		barInputDrafts:    map[string]map[string]string{},
		inputDrafts:       map[string]*inputDraft{},
		desktopWins:       map[string]*mygo.Window{},
		desktopWinSig:     map[string]string{},
		detailWins:        map[string]*mygo.Window{},
	}
	a.floatingBarFlyoutID = ui.NewSignal("")
	a.floatingBarState.items = ui.NewSignalFunc([]*floatingBarEntry(nil), slices.Equal)
	a.floatingBarState.contentWidth = ui.NewSignal(0)
	a.dataDir = filepath.Dir(st.Path())
	a.initMonitor()
	a.cache = cache.Open(filepath.Join(a.dataDir, "cache"))
	a.forced = map[string]bool{}
	a.samples = feed.NewStore(filepath.Join(a.dataDir, "feeds"))
	a.runner = feed.NewRunner(feed.Mux{
		HTTP:      feed.HTTPFetcher{Client: a.client},
		AllowExec: func() bool { return a.store.Settings().AllowExec },
	}, a.samples)
	a.cmdHistory = cmdrun.NewHistoryStore(filepath.Join(a.dataDir, "commands"))
	a.cmdRunner = cmdrun.NewRunner(a.cmdHistory, a.allowCommandExec)
	hadExistingStore := st.Seeded()
	a.initCredentials()
	if vs, err := engine.NewVaultStorage(a.dataDir, nil); err == nil {
		engine.SetDefaultStorageBackend(vs)
	}
	if err := a.seed(); err != nil {
		return nil, err
	}
	if err := a.ensureBuiltins(); err != nil {
		return nil, err
	}
	if err := a.ensureBuiltinTables(); err != nil {
		return nil, err
	}
	if err := a.ensureBuiltinBars(); err != nil {
		return nil, err
	}
	if err := a.ensureBuiltinCommands(); err != nil {
		return nil, err
	}
	a.set = st.Settings()
	if hadExistingStore && !a.set.Onboarded {
		a.set.Onboarded = true
		_ = st.SetSettings(a.set)
	}
	a.syncPlugins()
	a.syncDeclaredCredentials()
	a.ensureHomeViews()
	for id, c := range a.set.Components {
		if c.Home.Style != "" {
			a.styles[id] = c.Home.Style
		}
	}
	if offline {
		a.set.Offline = true
		if err := st.SetSettings(a.set); err != nil {
			return nil, err
		}
	}
	switch a.set.Lang {
	case langZH:
		a.langIdx = 1
	case langEN:
		a.langIdx = 2
	case langJA:
		a.langIdx = 3
	case langRU:
		a.langIdx = 4
	}
	setLang(a.set.Lang)
	setSkin(a.set.Skin)
	setThemeMode(a.set.ThemeMode)
	setAccentColor(a.set.AccentColor)
	a.themeIdx = 0
	switch a.set.ThemeMode {
	case themeLight:
		a.themeIdx = 1
	case themeDark:
		a.themeIdx = 2
	}
	a.skinIdx = 0
	if curSkin() == skinMac9 {
		a.skinIdx = 1
	}
	if !offline && !a.set.Onboarded {
		a.router.Replace("/welcome")
		a.refreshCommunity()
	}
	return a, nil
}

// attach connects the app to its window, so that runs can post results, and
// starts background maintenance loops appropriate for the platform.
func (a *app) attach(w *mygo.Window) {
	a.win = w
	if w != nil {
		barui.SetPreviewMainRunner(mygo.RunOnMain)
		w.OnClosed(func() { barui.SetPreviewMainRunner(nil) })
	}
	a.syncAppearance()
	mygo.Theme.OnUpdated(func() {
		a.post(func() {
			a.invalidateAll()
			a.syncAppearanceState(false)
		})
	})
	w.OnHide(func() {
		a.setPaused(true)
		a.scheduleHideMemoryTrim()
	})
	w.OnShow(func() {
		a.cancelHideMemoryTrim()
		a.setPaused(false)
		a.sched.Wake()
	})
	mygo.Power.OnResume(func() {
		a.cancelHideMemoryTrim()
		a.setPaused(false)
		a.sched.Wake()
	})
	mygo.App.OnMemoryWarning(func() { a.post(a.onMemoryWarning) })
	schedulePostStartupMemoryReturn()
	a.sched = newComponentScheduler(a)
	a.sched.Start()
	go a.checkCommunityUpdatesBackground()
	if !isMobile() {
		go a.watchPlugins()
		a.startMonitor()
		a.applyMCP()
		a.syncMenuBar()
		a.syncDesktopWidgets()
		if runtime.GOOS == "windows" {
			a.setupThumbBar(w)
		}
	}
}

// setupThumbBar registers Windows taskbar thumbnail preview buttons (ignored
// on platforms where SetThumbBar returns ErrUnsupported).
func (a *app) setupThumbBar(w *mygo.Window) {
	if w == nil {
		return
	}
	icon := thumbRefreshIconPNG()
	if len(icon) == 0 {
		return
	}
	_ = w.SetThumbBar([]mygo.ThumbButton{
		{
			Icon:    icon,
			ToolTip: tr("刷新全部卡片"),
			Click: func(*mygo.ThumbButton, *mygo.Window) {
				a.refreshAllHome(a.store.Scripts())
			},
		},
	})
}

func thumbRefreshIconPNG() []byte {
	const size = 16
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	cx, cy := 7.5, 7.5
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			r := math.Hypot(dx, dy)
			if r >= 4.0 && r <= 6.2 && !(dx > 1.5 && dy < -1.0) {
				img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 235})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

func (a *app) effectiveDark() bool {
	if curSkin() == skinMac9 {
		return false
	}
	switch curThemeMode() {
	case themeLight:
		return false
	case themeDark:
		return true
	}
	if a.win != nil {
		return mygo.Theme.IsDark()
	}
	return a.lastDark
}

func (a *app) effectiveThemeName() string {
	if a.effectiveDark() {
		return "dark"
	}
	return "light"
}

func (a *app) syncAppearance() {
	a.syncAppearanceState(true)
}

func (a *app) syncAppearanceState(updateNative bool) {
	if updateNative && a.win != nil {
		applyNativeThemeSource()
	}
	themeName := a.effectiveThemeName()
	for id, inst := range a.barInsts {
		if inst != nil {
			inst.SetAppearance(themeName, a.barFlyoutActive[id])
		}
	}
	a.post(func() { a.bumpBar() })
	if a.settingsWin != nil {
		a.settingsWin.Update(func() {})
	}
	for _, f := range a.barFlyouts {
		if f != nil {
			f.Update(func() {})
		}
	}
	a.redrawDetailWindows()
	a.redrawDesktopWidgets()
	if a.floatingBarWin != nil {
		a.syncFloatingBar()
	}
}

// post runs fn on the main thread.
func (a *app) post(fn func()) {
	a.postWaking(fn, a.bump)
}

// postQuiet runs fn on the main thread without bumping app or bar revisions
// unless fn triggers one itself. Used by periodic scheduler checks that may
// have no due work.
func (a *app) postQuiet(fn func()) {
	a.postWaking(fn, func() {})
}

// postBar runs fn on the main thread for a .bar component update and wakes
// only the bar surfaces. A component living in the menu bar refreshes on its
// own timer; waking the app's whole revision for that rebuilt the main window
// and every other view on each fetch settling, which is what made a component
// with a slow or half-failing network stall the app.
func (a *app) postBar(fn func()) {
	a.postWaking(fn, a.bumpBar)
}

// postBarFor runs fn on the main thread for one .bar component and wakes only
// that component's surfaces plus multi-component summaries, avoiding rebuilds
// of other open menu bar flyouts or previews.
func (a *app) postBarFor(id string, fn func()) {
	a.postWaking(fn, func() { a.bumpBarFor(id) })
}

func (a *app) postWaking(fn func(), wake func()) {
	if a.win == nil {
		a.headlessMu.Lock()
		if a.headlessClosed {
			a.headlessMu.Unlock()
			return
		}
		if a.revMounted.Load() && (isHeadlessMainGoroutine == nil || !isHeadlessMainGoroutine(a)) {
			a.headlessPosts = append(a.headlessPosts, func() {
				fn()
				if wake != nil {
					wake()
				}
			})
			a.headlessMu.Unlock()
			return
		}
		a.headlessMu.Unlock()
		fn()
		if a.revMounted.Load() && wake != nil {
			wake()
		}
		return
	}
	a.win.Update(func() {
		fn()
		if wake != nil {
			wake()
		}
	})
}

var isHeadlessMainGoroutine func(*app) bool

// drainHeadlessPosts runs queued background UI callbacks on the test/UI thread.
func (a *app) drainHeadlessPosts() {
	if a == nil || a.win != nil {
		return
	}
	for {
		a.headlessMu.Lock()
		if a.headlessClosed || len(a.headlessPosts) == 0 {
			a.headlessMu.Unlock()
			return
		}
		posts := a.headlessPosts
		a.headlessPosts = nil
		a.headlessMu.Unlock()
		for _, fn := range posts {
			fn()
		}
	}
}

// closeHeadless marks a headless test app closed so lingering background workers
// drop late UI callbacks without touching global reactive state.
func (a *app) closeHeadless() {
	if a == nil {
		return
	}
	a.headlessMu.Lock()
	a.headlessClosed = true
	a.headlessPosts = nil
	a.headlessMu.Unlock()
	if onHeadlessUnregister != nil {
		onHeadlessUnregister(a)
	}
}

var onHeadlessUnregister func(*app)

// metaOf returns the meta of sc, compiled once per (id, lang, source) without
// concatenating the multi-KB source string on every frame.
func (a *app) metaOf(sc store.Script) (engine.Meta, error) {
	if sc.IsTable() {
		return tableMeta(sc), nil
	}
	lang := curLang()
	if e, ok := a.metas[sc.ID]; ok && e.lang == lang && e.source == sc.Source {
		return e.meta, e.err
	}
	if sc.IsBar() {
		m := a.barMeta(sc)
		a.metas[sc.ID] = metaEntry{lang: lang, source: sc.Source, meta: m, resolved: spec.Resolve(m)}
		return m, nil
	}
	e := metaEntry{lang: lang, source: sc.Source}
	if s, err := engine.CompileLang(sc.Name, sc.Source, lang); err != nil {
		if decl, hasUI, derr := fabric.InspectJS(sc.ID, sc.Source); derr == nil && decl != nil && decl.IsDataOnly(hasUI) {
			name := firstNonEmpty(sc.Name, decl.ID)
			m := engine.Meta{
				Name:        name,
				Description: decl.Description,
				Version:     firstNonEmpty(decl.Version, "1.0.0"),
				Icon:        "server",
				Category:    "network",
				Platforms:   []string{caps.Desktop, caps.Mobile},
				Credentials: decl.Credentials,
			}
			e.meta = m
			e.resolved = spec.Resolve(m)
		} else {
			e.err = err
		}
	} else {
		m := s.Meta
		if s.HasData() || strings.Contains(sc.Source, "export default") {
			if decl, hasUI, derr := fabric.InspectJS(sc.ID, sc.Source); derr == nil && decl != nil && decl.IsDataOnly(hasUI) {
				if m.Icon == "" {
					m.Icon = "server"
				}
				if m.Description == "" {
					m.Description = decl.Description
				}
				if m.Version == "" {
					m.Version = firstNonEmpty(decl.Version, "1.0.0")
				}
				if len(m.Credentials) == 0 {
					m.Credentials = decl.Credentials
				}
			}
		}
		e.meta = m
		e.resolved = spec.Resolve(e.meta)
	}
	a.metas[sc.ID] = e
	return e.meta, e.err
}

// viewOf returns the selected option index of each dimension under key, and
// the value of each selected option.
func (a *app) viewOf(key string, dims []engine.Dim) ([]int, map[string]float64) {
	if len(dims) == 0 {
		return nil, nil
	}
	idx := a.dims[key]
	if len(idx) != len(dims) {
		idx = make([]int, len(dims))
		a.dims[key] = idx
	}
	vals := make(map[string]float64, len(dims))
	for i, d := range dims {
		if len(d.Options) == 0 {
			continue
		}
		if idx[i] >= len(d.Options) {
			idx[i] = 0
		}
		vals[d.Key] = d.Options[idx[i]].Value
	}
	return idx, vals
}

// runKey names the run of script id with the values of its dimensions.
func runKey(id string, dims []engine.Dim, vals map[string]float64) string {
	if len(dims) == 0 {
		return id
	}
	var b strings.Builder
	b.Grow(len(id) + len(dims)*16)
	b.WriteString(id)
	var numBuf [32]byte
	for _, d := range dims {
		b.WriteByte('|')
		b.WriteString(d.Key)
		b.WriteByte('=')
		b.Write(strconv.AppendFloat(numBuf[:0], vals[d.Key], 'g', -1, 64))
	}
	return b.String()
}

// selOf returns the selected point of the chart under key, -1 for none.
func (a *app) selOf(key string) *int {
	if s, ok := a.sels[key]; ok {
		return s
	}
	v := -1
	a.sels[key] = &v
	return &v
}

// scrollState returns a persistent ScrollState for key so scroll containers
// preserve their position across ui.Dynamic rebuilds and back navigation.
func (a *app) scrollState(key string) *ui.ScrollState {
	if a == nil || key == "" {
		return nil
	}
	if a.scrolls == nil {
		a.scrolls = map[string]*ui.ScrollState{}
	}
	if s, ok := a.scrolls[key]; ok {
		return s
	}
	s := ui.NewScrollState()
	a.scrolls[key] = s
	return s
}

// resetScroll returns the tracked scroll container under key to the top.
func (a *app) resetScroll(key string) {
	if a == nil || a.scrolls == nil || key == "" {
		return
	}
	if s, ok := a.scrolls[key]; ok {
		s.ScrollTo(0, 0)
	}
}

// startState is what a card shows while its run is under way: its last saved
// result, marked as old and updating, when there is one, and a loading state
// when not. A refresh shows the same, so that the card keeps its pictures and
// figures while the new result comes in; the refresh only decides that the
// network is asked (ensure).
func (a *app) startState(sc store.Script, key string, meta engine.Meta) *runState {
	if res, ok := a.shown[key]; ok {
		return &runState{old: true, updating: true, res: res}
	}
	if res, ok := a.savedResult(sc, key, meta); ok {
		return &runState{old: true, updating: true, res: res}
	}
	if meta.NetProbe != nil && a.netProbeFn == nil {
		if s, err := engine.CompileLang(sc.Name, sc.Source, curLang()); err == nil {
			now := a.now()
			_, tz := now.Zone()
			if res, err := s.Run(context.Background(), engine.Input{
				Now:      now,
				Lang:     curLang(),
				Theme:    a.effectiveThemeName(),
				TZOffset: tz,
				OS:       caps.OS(),
				Kind:     caps.Platform(),
				Granted:  a.grantedList(sc),
				NetProbe: sampleNetProbeData(now),
			}); err == nil && hasResult(res) {
				res.Stale = true
				res.DataAt = now.UnixMilli()
				return &runState{old: true, updating: true, res: res}
			}
		}
	}
	return &runState{loading: true}
}

// ensure returns the run under key for sc, starting one if there is none yet.
// A script that reads the network shows its last result at once, then the new
// one when the run is done; if the run fails, the last result stays, marked as
// old.
func (a *app) ensure(key string, sc store.Script, vals map[string]float64) *runState {
	return a.ensureSources(key, sc, vals, nil)
}

func isDraftRunKey(key string) bool {
	return key == draftKey || strings.HasPrefix(key, draftKey+"|") || strings.HasPrefix(key, draftKey+"#")
}

func (a *app) ensureSources(key string, sc store.Script, vals map[string]float64, forceOnly map[string]bool) *runState {
	if !isDraftRunKey(key) && !a.componentConfig(sc).Enabled {
		return &runState{err: fmt.Errorf("%s", tr("已停用"))}
	}
	if st, ok := a.runs[key]; ok {
		return st
	}
	meta, _ := a.metaOf(sc)
	if meta.Live != nil {
		if a.live.at == nil {
			a.live.at = map[string]time.Time{}
		}
		a.live.at[sc.ID] = a.now()
	}
	st := a.startState(sc, key, meta)
	a.runs[key] = st
	// The run reads the table off the main thread, and the editor changes it.
	sc.Table = sc.Table.Clone()
	force := a.forced[sc.ID]
	delete(a.forced, sc.ID)
	if force {
		forceOnly = nil
	}
	saved := st.res
	page := a.pageIndexOf(sc.ID)
	// Read the inputs on the same UI turn as the run key; a background run
	// must never store a newer edit's result under an earlier snapshot key.
	input := pageRun{params: a.varsOf(sc, meta), force: force, forceOnly: forceOnly}
	run := func() {
		res, err := a.executePageWithParams(sc, vals, page, &input)
		if err == nil {
			a.saveResult(sc, key, meta, res)
		}
		a.post(func() {
			if a.runs[key] != st {
				return // superseded by a newer run
			}
			if err == nil && !strings.HasPrefix(key, draftKey) {
				if len(input.options) > 0 {
					a.dynamicOptions.Store(sc.ID, input.options)
				} else {
					a.dynamicOptions.Delete(sc.ID)
				}
			}
			st.loading, st.updating = false, false
			st.finished = time.Now()
			refreshingNow := a.isRefreshing(sc.ID)
			var failMsg string
			if (err != nil || ((len(meta.Sources) > 0 || meta.NetProbe != nil) && !hasResult(res))) && st.old && hasResult(saved) {
				st.res, st.res.Stale = saved, true
				st.res.RenderStats, st.res.Health = res.RenderStats, res.Health
				// Preserve diagnostic logs from the failed attempt instead of
				// overwriting them with the older successful cached run's logs.
				if len(res.Logs) > 0 {
					st.res.Logs = append([]string(nil), res.Logs...)
				} else if err != nil {
					st.res.Logs = append(append([]string(nil), saved.Logs...), fmt.Sprintf("[%s] [error] %s", a.now().Format("15:04:05"), err.Error()))
				}
				if err != nil {
					failMsg = err.Error()
				} else if logErr := latestLogError(res.Logs); logErr != "" {
					failMsg = logErr
				} else {
					failMsg = tr("请求失败，已保留缓存")
				}
				if refreshingNow {
					a.finishRefresh(sc.ID, false, failMsg)
				}
				a.menuBarRan(sc.ID)
				return
			}
			if !hasResult(res) {
				res.Stale, res.DataAt = false, 0
			}
			st.old = false
			st.res = res
			st.err = err
			if err == nil && !res.Stale && !strings.HasPrefix(key, draftKey) {
				a.notifyCard(sc, meta, res.Notification)
			}
			if refreshingNow {
				switch {
				case err != nil:
					failMsg = err.Error()
				case res.Stale && !a.currentSettings().Offline:
					if logErr := latestLogError(res.Logs); logErr != "" {
						failMsg = logErr
					} else {
						failMsg = tr("部分数据源刷新失败")
					}
				case latestLogError(res.Logs) != "":
					failMsg = latestLogError(res.Logs)
				default:
					if rst, ok := a.refreshStates[sc.ID]; ok && rst.feedErr != "" {
						failMsg = rst.feedErr
					}
				}
				a.finishRefresh(sc.ID, failMsg == "", failMsg)
			}
			a.menuBarRan(sc.ID)
		})
	}
	if a.win == nil {
		run()
	} else {
		go run()
	}
	return st
}

// invalidate drops every run of key, and of the dimensions under it, so that
// they start again on the next frame.
func (a *app) invalidate(key string) {
	a.dropComponentRuns(key)
	a.bump()
}
func (a *app) dropComponentRuns(key string) {
	for k, st := range a.runs {
		if k == key || strings.HasPrefix(k, key+"|") {
			a.keepShown(k, st)
			delete(a.runs, k)
		}
	}
}

// keepShown remembers the result a run shows, before the run is dropped to run
// again. The editor's previews are not kept: a preview of one script is not a
// result of another.
func (a *app) keepShown(key string, st *runState) {
	if st == nil || strings.HasPrefix(key, draftKey) || !hasResult(st.res) {
		return
	}
	if a.shown == nil {
		a.shown = map[string]engine.Result{}
	}
	a.shown[key] = st.res
}

// hasResult says whether a result has real content worth keeping on screen or
// on disk, not an empty run or a "--" placeholder from a failed source.
func hasResult(r engine.Result) bool {
	return (r.Big != "" && r.Big != "--") || r.Tiles != nil || r.QR != nil || r.Chart != nil || r.ProgressBar != nil || len(r.Images) > 0 || len(r.Stats) > 0
}

// cardMenuOpen is the open state of a card's right-click menu.
func (a *app) cardMenuOpen(id string) *bool {
	if a.cardMenus == nil {
		a.cardMenus = map[string]*bool{}
	}
	if open, ok := a.cardMenus[id]; ok {
		return open
	}
	open := new(bool)
	a.cardMenus[id] = open
	return open
}

// invalidateWhere drops the runs of the scripts that pick reports for, and
// leaves every other card as it is.
func (a *app) invalidateWhere(pick func(sc store.Script, m engine.Meta) bool) {
	for _, sc := range a.store.Scripts() {
		m, err := a.metaOf(sc)
		if err != nil {
			continue
		}
		if pick(sc, m) {
			a.invalidate(sc.ID)
		}
	}
}

// invalidateMetric drops the runs of the scripts that read metric as an input.
func (a *app) invalidateMetric(metric string) {
	a.invalidateWhere(func(_ store.Script, m engine.Meta) bool {
		for _, in := range m.Inputs {
			if in.Metric == metric {
				return true
			}
		}
		return false
	})
	a.invalidate(draftKey)
}

// invalidateAll drops every run.
func (a *app) invalidateAll() {
	for k, st := range a.runs {
		a.keepShown(k, st)
	}
	a.runs = map[string]*runState{}
	a.bump()
}

// invalidateForLang drops cached in-memory results without retaining the old
// language's output in a.shown, so switching languages never keeps stale text.
func (a *app) invalidateForLang() {
	a.shown = map[string]engine.Result{}
	a.runs = map[string]*runState{}
	a.bump()
	a.bumpBar()
}

// execute compiles sc, fetches its sources and renders it with the values
// of its dimensions. It does not touch the UI, so it may run on any goroutine.
func (a *app) execute(sc store.Script, vals map[string]float64) (engine.Result, error) {
	return a.executeOpt(sc, vals, false)
}

// executeOpt is execute; force asks the network for every source, whatever the
// cache holds (the user pressed refresh).
func (a *app) currentSettings() store.Settings {
	if a.store != nil {
		return a.store.Settings()
	}
	return a.set
}

func (a *app) executeOpt(sc store.Script, vals map[string]float64, force bool) (engine.Result, error) {
	return a.executePage(sc, vals, force, a.pageIndexOf(sc.ID))
}

func (a *app) executePage(sc store.Script, vals map[string]float64, force bool, page int) (engine.Result, error) {
	return a.executePageWithParams(sc, vals, page, &pageRun{force: force})
}

type pageRun struct {
	params    map[string]string
	force     bool
	forceOnly map[string]bool
	options   map[string][]engine.VarOption
}

func (a *app) executePageWithParams(sc store.Script, vals map[string]float64, page int, run *pageRun) (engine.Result, error) {
	vars, force := run.params, run.force
	if sc.IsTable() {
		return a.tableResult(sc), nil
	}
	if sc.IsBar() {
		m := a.barMeta(sc)
		if r := a.specOf(sc); !r.SupportsOS(caps.OS()) {
			return engine.Result{}, errUnsupported(r)
		}
		return engine.Result{Title: m.Name, Icon: m.Icon}, nil
	}
	// The system first, then the user's permission: a script that cannot run
	// here, or that uses what it was not allowed, does not start.
	if r := a.specOf(sc); !r.SupportsOS(caps.OS()) {
		return engine.Result{}, errUnsupported(r)
	}
	if missing := a.missingGrants(sc); len(missing) > 0 {
		return engine.Result{}, errNeedsGrant(missing)
	}
	s, err := engine.CompileLang(sc.Name, sc.Source, curLang())
	if err != nil {
		return engine.Result{}, err
	}
	s = s.BindScriptID(sc.ID)
	now := a.now()
	_, tz := now.Zone()
	set := a.currentSettings()
	opt := engine.FetchOptions{TTL: sourceTTL, Offline: set.Offline, Force: force, ForceOnly: run.forceOnly, Lang: curLang()}
	opt.LiveTTL = s.Meta.LiveTTL()
	if a.cache != nil {
		opt.Cache = cacheAdapter{a.cache}
	}
	// The variables the user chose fill the sources: each combination is its
	// own URL, so its own cache and history.
	if vars == nil {
		vars = a.varsOf(sc, s.Meta)
	}
	expandedHeaders := make(map[string]map[string]string, len(s.Meta.SourceHeaders))
	for name, hdrs := range s.Meta.SourceHeaders {
		m := make(map[string]string, len(hdrs))
		for k, v := range hdrs {
			m[k] = engine.ExpandVars(v, now, vars)
		}
		expandedHeaders[name] = m
	}
	opt.Headers = expandedHeaders
	reqs := make(map[string]engine.Request, len(s.Meta.Sources))
	keys := make(map[string]string, len(s.Meta.Sources))
	for name, src := range s.Meta.Sources {
		r := src.Request(now, vars)
		r.ScriptID = sc.ID
		for k, v := range expandedHeaders[name] {
			r.Headers[k] = v
		}
		reqs[name] = r
	}
	httpClient := a.client
	if a.credMgr != nil && len(s.Meta.Credentials) > 0 {
		a.credMgr.RegisterSpecs(sc.ID, s.Meta.Credentials)
		httpClient = a.credMgr.WrapClient(a.client, s.Meta.Credentials, nil)
		opt.CacheSalt = fmt.Sprintf("cred=%d", a.credMgr.Revision(s.Meta.Credentials))
		for name, r := range reqs {
			r.URL = a.credMgr.ExpandTemplate(r.URL, s.Meta.Credentials)
			r.Body = a.credMgr.ExpandTemplate(r.Body, s.Meta.Credentials)
			for k, v := range r.Headers {
				r.Headers[k] = a.credMgr.ExpandTemplate(v, s.Meta.Credentials)
			}
			for j := range r.Fallbacks {
				r.Fallbacks[j].URL = a.credMgr.ExpandTemplate(r.Fallbacks[j].URL, s.Meta.Credentials)
				r.Fallbacks[j].Body = a.credMgr.ExpandTemplate(r.Fallbacks[j].Body, s.Meta.Credentials)
				for k, v := range r.Fallbacks[j].Headers {
					r.Fallbacks[j].Headers[k] = a.credMgr.ExpandTemplate(v, s.Meta.Credentials)
				}
			}
			reqs[name] = r
		}
		for name, hdrs := range expandedHeaders {
			for k, v := range hdrs {
				hdrs[k] = a.credMgr.ExpandTemplate(v, s.Meta.Credentials)
			}
			expandedHeaders[name] = hdrs
		}
	}
	if len(reqs) > 0 && a.dataDir != "" {
		if cookiesPath := bar.CookiesPath(a.dataDir, sc.ID); cookiesPath != "" {
			if _, statErr := os.Stat(cookiesPath); statErr == nil {
				if jar, err := bar.NewCookieJar(cookiesPath); err == nil && jar.Count() > 0 {
					for name, r := range reqs {
						if hdr := jar.HeaderFor(r.URL); hdr != "" {
							if r.Headers == nil {
								r.Headers = map[string]string{}
							}
							if _, exists := r.Headers["Cookie"]; !exists {
								r.Headers["Cookie"] = hdr
							}
						}
						for j := range r.Fallbacks {
							if hdr := jar.HeaderFor(r.Fallbacks[j].URL); hdr != "" {
								if r.Fallbacks[j].Headers == nil {
									r.Fallbacks[j].Headers = map[string]string{}
								}
								if _, exists := r.Fallbacks[j].Headers["Cookie"]; !exists {
									r.Fallbacks[j].Headers["Cookie"] = hdr
								}
							}
						}
						reqs[name] = r
					}
				}
			}
		}
	}
	for name, request := range reqs {
		keys[name] = request.CacheKey()
	}
	opt.CustomFetcher = func(ctx context.Context, fn string, args map[string]any) ([]byte, error) {
		return s.InvokeCustomSource(ctx, fn, args, vars, now, opt.Lang, httpClient)
	}
	sources, info := engine.FetchRequests(context.Background(), httpClient, reqs, now, opt)
	var credRuntime map[string]cred.RuntimeData
	if a.credMgr != nil && len(s.Meta.Credentials) > 0 {
		credRuntime = a.credMgr.RuntimeDataMap(s.Meta.Credentials)
	}
	var history map[string][]engine.HistoryPoint
	if names, n := historyWanted(s.Meta); len(names) > 0 && opt.Cache != nil {
		history = engine.HistoryOf(opt.Cache, keys, names, n, now)
	}
	var netProbe any
	var npAt int64
	var npStale bool
	if s.Meta.NetProbe != nil {
		netProbe, npAt, npStale = a.netProbeInput(*s.Meta.NetProbe, force, now)
	}
	var metrics map[string][]engine.Point
	if a.store != nil && (len(s.Meta.Inputs) > 0 || strings.Contains(sc.Source, "metrics")) {
		metrics = a.store.Metrics()
	}
	run.options = dynamicVarOptions(s.Meta.Vars, sources)
	res, err := s.Run(context.Background(), engine.Input{
		Now:         now,
		Lang:        curLang(),
		Theme:       a.effectiveThemeName(),
		TZOffset:    tz,
		OS:          caps.OS(),
		Kind:        caps.Platform(),
		Granted:     a.grantedList(sc),
		View:        vals,
		Page:        page,
		Metrics:     metrics,
		Feeds:       a.feedInput(s.Meta.Feeds, now),
		Commands:    a.commandInput(s.Meta.Commands),
		Credentials: credRuntime,
		Usage:       a.usageInput(s.Meta.Usage, now),
		Settings: map[string]any{
			"weightUnit": set.WeightUnit,
			"offline":    set.Offline,
		},
		Sources:    sources,
		SourceInfo: info,
		History:    history,
		Vars:       vars,
		NetProbe:   netProbe,
	})
	if err == nil {
		res.DataAt, res.Stale = dataTimes(info)
		if s.Meta.NetProbe != nil {
			if npAt > 0 && (res.DataAt == 0 || npAt < res.DataAt) {
				res.DataAt = npAt
			}
			if npStale && len(s.Meta.Sources) == 0 {
				res.Stale = true
			}
		}
		res.Images = a.keepImages(sc, res.Images, now)
	}
	if len(reqs) > 0 {
		okLogs, errLogs := buildSourceFetchLogs(reqs, info, now)
		if len(okLogs) > 0 || len(errLogs) > 0 {
			combined := make([]string, 0, len(okLogs)+len(res.Logs)+len(errLogs))
			combined = append(combined, okLogs...)
			combined = append(combined, res.Logs...)
			combined = append(combined, errLogs...)
			if len(combined) > 64 {
				combined = combined[len(combined)-64:]
			}
			res.Logs = combined
		}
	}
	return res, err
}

func buildSourceFetchLogs(reqs map[string]engine.Request, info map[string]engine.SourceInfo, now time.Time) (okLogs, errLogs []string) {
	if len(reqs) == 0 {
		return nil, nil
	}
	names := make([]string, 0, len(reqs))
	for name := range reqs {
		names = append(names, name)
	}
	sort.Strings(names)
	ts := now.Format("15:04:05")
	for _, name := range names {
		r := reqs[name]
		in := info[name]
		uStr := sanitizeScriptLogURL(r.URL)
		if r.CustomFetch != nil {
			uStr = r.CustomFetch.Fetch + "()"
		}
		if strings.TrimSpace(in.Error) != "" {
			suffix := ""
			if in.Cached {
				suffix = " (using cache)"
			}
			errLogs = append(errLogs, fmt.Sprintf("[%s] [error] %s %s -> %s%s", ts, name, uStr, strings.TrimSpace(in.Error), suffix))
		} else if in.Cached {
			okLogs = append(okLogs, fmt.Sprintf("[%s] %s %s -> cached", ts, name, uStr))
		} else {
			okLogs = append(okLogs, fmt.Sprintf("[%s] OK %s %s", ts, name, uStr))
		}
	}
	return okLogs, errLogs
}

func sanitizeScriptLogURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.User = nil
	if u.RawQuery != "" {
		q := u.Query()
		changed := false
		for k := range q {
			lk := strings.ToLower(k)
			if strings.Contains(lk, "key") || strings.Contains(lk, "token") || strings.Contains(lk, "secret") || strings.Contains(lk, "pass") || strings.Contains(lk, "auth") {
				q.Set(k, "***")
				changed = true
			}
		}
		if changed {
			u.RawQuery = q.Encode()
		}
	}
	return u.String()
}

const settingsDebounceDelay = 200 * time.Millisecond

// flushSettings immediately writes any debounced settings change to disk.
func (a *app) flushSettings() {
	if a == nil || a.store == nil {
		return
	}
	a.settingsFlushMu.Lock()
	if a.settingsFlushTimer != nil {
		a.settingsFlushTimer.Stop()
		a.settingsFlushTimer = nil
	}
	dirty := a.settingsDirty
	a.settingsDirty = false
	a.settingsFlushMu.Unlock()
	if dirty {
		_ = a.store.Flush()
	}
}

// persistSettings updates settings in memory immediately and coalesces disk
// writes (200 ms debounce in live windows; synchronous in headless tests).
func (a *app) persistSettings() {
	if a.win == nil {
		if err := a.store.SetSettings(a.set); err != nil {
			a.pushToast(tr("保存失败：")+err.Error(), "", "error", "", nil)
		}
		a.set = a.store.Settings()
	} else {
		a.store.SetSettingsMemory(a.set)
		a.set = a.store.Settings()
		a.settingsFlushMu.Lock()
		a.settingsDirty = true
		if a.settingsFlushTimer != nil {
			a.settingsFlushTimer.Stop()
		}
		a.settingsFlushTimer = time.AfterFunc(settingsDebounceDelay, func() {
			a.flushSettings()
		})
		a.settingsFlushMu.Unlock()
	}
	// A setting may be changed in either window: redraw both.
	a.post(func() {})
	if a.settingsWin != nil {
		a.settingsWin.Update(func() {})
	}
	a.redrawDetailWindows()
}

// saveSettings writes the working copy immediately and drops every run, since
// the settings can change what scripts show.
func (a *app) saveSettings() {
	a.settingsFlushMu.Lock()
	if a.settingsFlushTimer != nil {
		a.settingsFlushTimer.Stop()
		a.settingsFlushTimer = nil
	}
	a.settingsDirty = false
	a.settingsFlushMu.Unlock()
	if !a.commitSurfaceSettings(a.set) {
		return
	}
	a.post(func() {})
	if a.settingsWin != nil {
		a.settingsWin.Update(func() {})
	}
	a.redrawDetailWindows()
	for _, inst := range a.barInsts {
		if inst != nil && len(inst.Spec().Sources) != 0 {
			inst.SetOffline(a.set.Offline)
		}
	}
	if inst := a.barDraftInst; inst != nil && len(inst.Spec().Sources) != 0 {
		inst.SetOffline(a.set.Offline)
	}
	a.syncMonitorOffline()
	a.invalidateAll()
	a.bumpBar()
}

// fmtTime formats a Unix millisecond time for lists: local month, day, hour
// and minute.
func fmtTime(ms int64) string {
	return time.UnixMilli(ms).Format("01-02 15:04")
}

// homeScripts are the scripts shown as cards, in store order.
func (a *app) homeScripts() []store.Script {
	var out []store.Script
	for _, sc := range a.store.Scripts() {
		// A script this device cannot run has no card on it.
		if c := a.componentConfig(sc); c.Enabled && c.Home.Visible && a.supportsCard(sc) {
			out = append(out, sc)
		}
	}
	return out
}

// retiredBuiltins are old or duplicate built-in scripts that were removed in
// favor of cleaner modern replacements. Unmodified copies from earlier versions
// are cleaned up automatically in ensureBuiltins. Extra SHA-256 hashes listed
// here cover retired scripts that have no legacy testdata fixture.
var retiredBuiltins = map[string][]string{
	"ai-claude":       nil,
	"ai-deepseek":     nil,
	"ai-openrouter":   nil,
	"fxcny":           nil,
	"fxcny-kv":        {"77adc2af5afeda8f208c02f447687804077da14f676accddecdf23fecc4cabed"},
	"gold":            nil,
	"goldacc":         nil,
	"cnwx":            nil,
	"aqi":             nil,
	"goldacc-kv":      {"f178e44cf5475ef71bbb8fe09e8816df9d52dfe044550fea72015d23045c2116"},
	"fxcny-table":     {"0d4e3530e017213795b819e991f40d589ae3b67d083278227e6a5614f5603637"},
	"cnwx-kv":         {"29425518acecc4f6374dabcfdc4889caa247c380036ab70b7349676a3fbe4bd9"},
	"weight-contrib":  {"e3b3a243214d6c2b019e19cceba8664beb4d14fde470a0fbbb18fa5f91af3e60"},
	"ai-claude-neon":  {"b2b00a1743a4c583b4c70290904b2dfb347aef0af9c428d823e0786a3bcdf405"},
	"ai-balance-neon": {"9d2a242dc94dd352e9a15d6011f261a9be90e213b13ccccd6a8c1002479467ce"},
	"goldk":           {"24588d82ee43037da1e45ffc5d97aa07febd7debd19b82c4147bc75f8e321c00"},
	"weather":         {"e6a4a5bae9d91e69ae3f13c2cbc430a6264ed4ce552b662109d4e612c7708040"},
}

func isRetiredUnmodified(id, source string) bool {
	if refreshBuiltin(id, source) {
		return true
	}
	if fps := retiredBuiltins[id]; len(fps) > 0 {
		sum := sha256.Sum256([]byte(source))
		h := hex.EncodeToString(sum[:])
		for _, f := range fps {
			if h == f {
				return true
			}
		}
	}
	return false
}

// Only upgrade installed copies. A missing built-in may have been deleted.
func (a *app) ensureBuiltins() error {
	var toDelete []string
	var toUpsert []store.Script
	for id := range retiredBuiltins {
		sc, ok := a.store.Script(id)
		if !ok {
			continue
		}
		if (sc.Origin == store.OriginBuiltin || sc.Origin == "") && isRetiredUnmodified(id, sc.Source) {
			toDelete = append(toDelete, id)
		}
	}
	for _, b := range engine.Builtins() {
		if _, retired := retiredBuiltins[b.ID]; retired {
			continue
		}
		sc, ok := a.store.Script(b.ID)
		if !ok || sc.Kind != "" || (sc.Origin != "" && sc.Origin != store.OriginBuiltin) {
			continue
		}
		if !refreshBuiltin(b.ID, sc.Source) {
			// A script saved before origins existed learns that it is built in.
			if sc.Origin == "" {
				sc.Origin = store.OriginBuiltin
				toUpsert = append(toUpsert, sc)
			}
			continue
		}
		s, err := engine.Compile(b.ID+".js", b.Source)
		if err != nil {
			return fmt.Errorf("builtin %s: %w", b.ID, err)
		}
		sc.Origin = store.OriginBuiltin
		sc.Source = b.Source
		sc.Name = s.Meta.Name
		if sc.Size == "" {
			sc.Size = s.Meta.DefaultSize
		}
		toUpsert = append(toUpsert, sc)
	}
	return a.store.ApplyScriptChanges(toDelete, toUpsert)
}

// refreshBuiltin is true when a stored builtin is an old version of the one
// that ships, and was never edited: the old gold script (hand records, no
// Tmini), the old gold K-line (sample candles), or a script with the chart
// colors of before the palette was refined.
func refreshBuiltin(id, source string) bool {
	switch id {
	case "gold":
		if !strings.Contains(source, "tmini.net/api/gold-price") {
			return true
		}
	case "goldk":
		if strings.Contains(source, "示例数据：还没有金价录入") {
			return true
		}
	}
	// A missing version can also mean a user replaced the source.
	if fingerprints := previousBuiltins[id]; len(fingerprints) > 0 {
		sum := sha256.Sum256([]byte(source))
		for _, f := range fingerprints {
			if hex.EncodeToString(sum[:]) == f {
				return true
			}
		}
	}
	for _, b := range engine.Builtins() {
		if b.ID == id {
			old := legacyColors(b.Source)
			return old != b.Source && source == old
		}
	}
	return false
}

// previousBuiltins are the SHA-256 fingerprints of the built-in scripts as they
// shipped in earlier versions. A stored copy with one of them was never edited,
// so it takes the new script on start; an edited copy is kept.
var previousBuiltins = map[string][]string{
	"token-hub-usage": {
		"bd6ecc1fd5dd3166cd17b7ef8894b8c9fcf5ea15d53d897821158d71f3887e4a",
	},
	"bing": {
		"18294423fbf8e4994db8ce521bd35ca31b47dab21ae399baa91549aefc6dee9a",
		"8b15d573b9f83915094be3f183a400e7da01c1e6b86d0d7ffca34f38df97b362",
		"bf7b04afa6e6fb29cc8eb09465eef0cbe5b1745f869a620bef48e2525691ba84",
	},
	"gold-kv": {
		"599d1236b7442081e2e93ee659e36fe71f73c3ffc2a5979fd197395553edec75",
		"865b9be09016f6a43aab052d86af0fee41a7acf519d69bf7abdb6480ed697a2c",
		"92959b191307ed3967f47288532e4c11c59bebf2be7793dc4ee89b970cbdce66",
	},
	"ai-claude": {
		"01d43a22fa4a5468002ae210e564ca9478e71d3b0c30b904e5e26323ef7dcc3e",
		"57920d75fca8033b91f46c783d68ccdc23713b206433db1ae4897853ab87be9a",
		"b6dce9d3d583d884c8010e5c480dafd8bab228d7954ae5356789abc65289a6dc",
		"f6b1d04666479750bc1700fb62b8597c922bdd8156e2361283d07bdd2cfda411",
	},
	"ai-deepseek": {
		"17979bf307a1e9a5a21ffef0ce78e29736b08b54e5fae00dd308d73911c8a77e",
		"6af299d782e7d4bc9c18cd73499b7648477acca2e2a46304944d52c860732e4b",
		"f5f55d13f2a56ee57f03f35a5cd648fb925b988960744a7da992177c8ad3e0fa",
	},
	"ai-openrouter": {
		"9ca38d8df202545e5910a78387fe029bebaa7d6b00927823d4de3fc081775e2e",
		"c4df543586af278eb2c74bd32ab04ba81591ce713ca6dc3a2b0c20eaab2cad38",
		"d8471910d8aa99cd3d12526009842700b568b3fe9b0b5ce0e81cc9de4a6d1eb3",
	},
	"gold": {
		"0277a3e4520967925e85a84ab230fd42976bb96c83823e9d29ff0fcfbdf53d74",
		"18b7d852d6d4215d88c1dc50dded64bda84598f840c5992e01802dfc6944143c",
		"4b0ed00df43b50c9128e73e8e0a38c47883b96e1527f807fc4173fd307da8f48",
		"506f1b9ebf031bd163db5a441bcaa43ded005599faeac77d1185321380d8c83a",
		"5f7e420061fd66e6450d66cc0332f2da22fa747d7f356653996bd536c50f510e",
		"bf7b399b3581617ddcd24ee6f2670efc92842e3dc6524e8c4a7d2d512cdb3601",
	},
	"goldacc": {
		"59d9d236c5a0df22d1a36ebebbcff871e9c1c9de27763d996cad451915f72f90",
		"69995db57cbee0af1ef11c4a3265862385cf775f0bdc6920fd5f2751c1820755",
		"adfccf450de4d4b75a823080718b51c5371eae0a930367ca2b0aff453a6a674c",
		"bb29525848fc3436cdacc9bfdb0fac6d2355f30b58f2cca24a6c25b3c912fac1",
	},
	"goldk": {
		"21474d818d19cf6e0102b3845d3bbad43e45ab791fd10c9cf958c5643eb5a3ca",
		"aceb6870c1ef7a46ab6b0a8a844a7019a72c889703b414a16f8413f9dc3e387f",
		"bc34812902296c0800b6c995d7695447a1f3fc7dfc4150030fc4928837c53526",
		"d5822e515716e7897db2c56f25fb739e8e2ec8f75a7a7e2eed60af8e104eb7c7",
		"f680c5fe268f5fefd8f75094611dbfceedeb557302800fc8446327ab480abb0e",
		"6b3d14d325c5eee9cafabce0b30c2c99675244e6627576bd0c3a3fe7e7031baa",
		"9ce541b1f15e902ee890ba02f65ccc960d5b9bb0d5eb3e35710815b7f6178fb8",
	},
	"weight": {
		"253e69d92ae30573fd1b20077b69dd3864daa16359f41abd564ab22eae57149d",
		"0f43a5ce93da26669fb0c5b462257d093695fa31d9558afb9a2ad7062d3617af",
		"2dddafbc1938f5294f9d73c207ed5ff7e16c1f81d13a67687601809d162f8944",
		"4cc49d899f15ab6c805525f5d4330ca0524ce51cd828ff8fff65eb35f165e99e",
		"e8d2bcaa0e5f41badc0fe7b8f0f230df2bd5a090547fecd157a26f05f3e90578",
		"3cd15b23eeeec673fd5ca9b78cab4337f80eaf6cf7e644fb6898f07147fb620d",
	},
	"fxcny": {
		"4889b8f502a3c31454a19124dd67d08662d4dab0b87081ed03de9543270d384e",
		"4efe2a6d4d67206c4b8b92d5d7eae023d9560e70bab67684fbbc6b6d8c03c35e",
		"bf9de9193b07055e571f89ad903f681fa2f9ad98a33910ef627d1b9e030167e9",
		"deaf30589c4cbdb5f65446f58f319cfae4c8e3aea697f50b74aa04f3163766b7",
	},
	"fx": {
		"8ba1977dc55355659f51fb6f43f3b80f4fedd83753bd91e03b8778615aa9cafb",
		"0d878adca9d18e653d30d766289e01adeb8db6dac7f19f7f64caee3e53c57468",
		"bef1d20129a0faa4d8ee06c34319bdc80746996bc2b52b9fba60794b11b9fed6",
		"e1c51dfb3ea10b04344eafd0327876f56b5f0465e9d581a3db9849c06e1a6907",
		"ec33aecef15f8e5f418b0411b88ee65fcb17ab076386fa89c34aab3c0b727938",
		"e6a7d2ebec9c4ce885d2558d18e96e5834f6cfee6a32504d93b9841ff420e050",
		"2bceaa99adcbf55fe59d52942be5a327ee906c876b2019966226c7ed91d15db9",
	},
	"weather": {
		"80201f5db46003ae5310433214c8db0641f41d6241152672f534a0c21d0ae643",
		"0098ead3b6349df77d9ddb91495179ff02d1b07a6a460c9d25d3d484e355b56a",
		"61d32c7ea19e34e37492597deaabcc9e3e8701ea86240f0344fec04966abb30c",
		"bb2691362cba6f5a58efe1b72ec03fdf0b1a5c70037d33c1b689b98cfb2c2471",
		"df88f52041b64e51c335b67c86de9818178d13c4acde824ce6b799dc5b1abd84",
		"9c6e27652d48ed658e16f54a312db4bed5e5fd77d52c3476d3c80bf5413e500a",
		"308614df85d571d29d7f25fbb0327e5ed459bc85ff8e92e1813c732e8a92e96e",
	},
	"aqi": {
		"8577e85043f4d9529b62ecb2abe1a28ec4de9d213a8afe77e4912ae671f84289",
		"dd3f05d81d39ca4e57c341e8035c38e6221d4f736bafb64c8f730c9b0fb00d30",
	},
	"btc": {
		"26b36f771479fdc59daadff7c70cdb6d86a10cc17ce935569cf4b51563d60e16",
		"8a04a645d916fe443f0b450518db27a4fcbeec5324122bae51da2c97cf117f6e",
		"abe59a2b07c31ef986f3af058828b88865afc623fcafb003519a3ccdaba5ec4d",
		"3628005b1dea6bef99fae799b93556a9fb5b4986f6864506e2e919fa8fe58653",
		"d0e2959e396e753d3ddd3052fde2e07c80999391430c6753b68274c6bc1b64e1",
	},
	"cnwx": {
		"a2a145f8e9f4c9e4bbfe5c60b7366640e17b25c8cbadee83d8e5de28d37dac34",
		"d46fda97fcf2256357d352919bfbeb555b1f3e3a6fee491ddb4f169fe7bc53ee",
	},
	"hs300": {
		"30482a41f0ffca6f1becda31e97abd690ea0bc2963910c5370218ae0be6b9adb",
		"d87f8755bd9cb8a05dcfc91a7c300b18f4c43e4641da24e4e83e316742d9c50d",
	},
	"aqi-neon": {
		"393623c84e61852fd19b8de7b925e207027a5aba63fa0795fd2d0749640c4457",
		"b2b06c747f4e0ebeeb556e54683501fade18c713ef72c8ef9537eb86b9115af1",
	},
	"cal": {
		"ba3aec5acad14d0f9051df8b316aa219ee9227654635f08899eabbd7c23d25ee",
		"4053ad7389aa232c915f67dda960217c3ccaa518b962c14c835cf904059600b8",
		"2136486af8ed5a0e11b497d247b26d01e88a3d6e98032c3cba8afc7c96e0dc71",
	},
	"ip-dashboard": {
		"3c78b224b2c2796d5cb9fbf82594d317db93798023a462259c4cfa026b099e74",
		"84e4a451a9b4ab2f66836acf2d060dcfa959c36c8f1c65a9b0d51c77e3b7f9e5",
		"d0fbe9202838429389a70d11f9d94f73ebd8b5b393c032020d61abab4c4bcc85",
	},
	"world-clock": {
		"24cc764d05a84c28e93735e418b9db4931491920c1e69d95e4238d2c2095f33b",
		"f5e9f94c21057311d3d286230f8348e9cf67faa8e5825a96c41e3f7330ef6714",
	},
	"year-countdown": {
		"c699aa30e1cb477fbf451e3682540a576121375c7ca0d924c6e0a49935e10200",
	},
}

// legacyColors writes a built-in script with the pastel chart colors it had
// before 0.1.3, to tell a stored copy that is just the old version from one the
// user changed.
func legacyColors(src string) string {
	for _, c := range [][2]string{
		{"#3B82F6", "#4FC3F7"}, {"#F97316", "#FF8A65"}, {"#10B981", "#81C784"},
		{"#EAB308", "#FFD54F"}, {"#F59E0B", "#FFB74D"}, {"#8B5CF6", "#BA68C8"},
	} {
		src = strings.ReplaceAll(src, c[0], c[1])
	}
	return src
}

// builtinIDs are the ids of the scripts that ship with the app.
func builtinIDs() map[string]bool {
	ids := map[string]bool{boardStatusID: true}
	for _, d := range builtinBars {
		ids[d.id] = true
	}
	for _, b := range engine.Builtins() {
		ids[b.ID] = true
	}
	return ids
}

// originOf is where a script came from. A script saved before origins existed
// is a plugin by its id, built in if it has a built-in's id, and the user's
// otherwise.
func (a *app) originOf(sc store.Script) string {
	switch {
	case isPluginScript(sc.ID):
		return store.OriginPlugin
	case sc.Origin != "":
		return sc.Origin
	case builtinIDs()[sc.ID]:
		return store.OriginBuiltin
	}
	return store.OriginUser
}
