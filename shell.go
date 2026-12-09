package main

// The window shell (from AudioSmith): the window, the sidebar and the
// router of pages and the overlays every page shares (command palette,
// the shortcut sheet, the settings dialog), and the theme; no status bar:
// notifications are cards at the foot of the sidebar. Its parts live in
// shell_*.go:
//
//	shell_nav.go       the sidebar and the icon rail
//	shell_commands.go  command registry, ⌘K palette, ? sheet, native menu, deep links
//	shell_notices.go   notification cards, the problems they report
//	shell_logs.go      logs page and panel
//	shell_settings.go  settings service wiring, the settings dialog, language, theme
//	pages.go           the pages of the sidebar

import (
	"context"
	"io"
	"log"
	"math"
	"os"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/core"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/logs"
	"github.com/hehehai/Auralink/internal/notify"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/actnowkit/redact"
)

// The main window's size, DIPs: by default and at the least. A size the
// window remembers (StateKey "main") wins over the default, so a window
// left larger by an older version keeps its size.
const (
	windowWidth     = 800
	windowHeight    = 520
	windowMinWidth  = 680
	windowMinHeight = 440
)

const (
	titleBarHeight = 52
	sidebarWidth   = 200
)

// baseFontSize is the platform's text size at 100 %: px scales sizes
// designed for it with the UI scale (settings.Appearance.Scale).
var baseFontSize = ui.LightTheme().FontSize

// px scales a size in DIPs designed at 100 % to the theme in use:
// ui.Text(s).Style(s.FontSize(px(t, 12))).
func px(t *ui.Theme, n float32) float32 { return n * t.FontSize / baseFontSize }

// shellState is the shell's view state and the services it owns.
type shellState struct {
	router *ui.Router
	// nav is the sidebar's choice; navShown the router path it was last
	// synced from (see syncNav).
	nav          *ui.Signal[string]
	navShown     string
	lastSettings string // settings section shown last
	// The settings dialog (0.3): open, and the router of its sections
	// ("/general"), which navigate drives from "/settings/…" paths.
	settingsOpen *ui.Signal[bool]
	setRouter    *ui.Router

	uiEpoch  *ui.Signal[int] // bumped on locale / UI scale / reduce-motion changes
	themeSig *ui.Signal[int] // bumped on theme / scale changes

	bus      *core.Bus
	settings settings.Service
	prefs    settings.Settings // the settings, as this thread last saw them
	notes    *notify.Center
	notices  []core.Notification // newest first
	logs     *logs.Ring

	// problemCode: the form of each problem shown (setProblem);
	// problemDismissed: the forms the user dismissed, not shown again
	// this run while they last.
	problemCode, problemDismissed map[string]string

	version string // the app's, beside Settings in the sidebar; "" in tests

	paletteOpen  *ui.Signal[bool]
	paletteQuery *ui.Signal[string]
	paletteSel   *ui.Signal[int]
	sheetOpen    *ui.Signal[bool]
	noticesOpen  *ui.Signal[bool] // the rail's popover of notifications
	logsPanel    *ui.Signal[bool]
	logsSource   *ui.Signal[string]
	logsQuery    *ui.Signal[string]
	logSel       logSelection // the lines selected (shell_logs_select.go)
	logsHeight   float32
	logsDirty    atomic.Bool // a redraw for new lines is on its way
	logsRev      *ui.Signal[int]

	navState          // shell_nav.go
	menuLocale string // locale the native menu was built in
	hasMenu    bool   // the app runs (not a test): it has a menu bar to build
	mainCtx    atomic.Pointer[ui.Context]
}

func newShellState() shellState {
	return shellState{
		router:       ui.NewRouter("/home"),
		nav:          ui.NewSignal("/home"),
		setRouter:    ui.NewRouter("/general"),
		settingsOpen: ui.NewSignal(false),
		uiEpoch:      ui.NewSignal(0),
		themeSig:     ui.NewSignal(0),
		paletteOpen:  ui.NewSignal(false),
		paletteQuery: ui.NewSignal(""),
		paletteSel:   ui.NewSignal(0),
		sheetOpen:    ui.NewSignal(false),
		noticesOpen:  ui.NewSignal(false),
		logsPanel:    ui.NewSignal(false),
		logsSource:   ui.NewSignal(""),
		logsQuery:    ui.NewSignal(""),
		logsRev:      ui.NewSignal(0),
		lastSettings: "general",
		logsHeight:   220,
		prefs:        settings.Defaults(),
	}
}

// openShell wires the shell to the library: its bus, the settings it
// keeps in the database, and the notification centre, which keeps info
// and warnings there too (document "notifications"). Logs stay in memory
// until main's wiring (connectShell) adds the files.
func (a *app) openShell(lib *library) {
	a.bus = lib.bus
	a.router.Transition = ui.PageFade
	a.settings = lib.settings
	a.prefs = lib.settings.Get()
	notes, err := notify.Open(context.Background(), lib.store.Documents(), a.bus)
	if err != nil {
		log.Printf("notifications: %v", err)
	}
	a.notes = notes
	a.notices, _ = notes.List(context.Background())
	a.logs = logs.New(logs.Options{Bus: a.bus, Redact: redact.Text})
	a.initSettingsForm()
	a.loadSettingsForm()

	core.On(a.bus, func(ev core.NotificationPosted) {
		a.post(func() { a.noticePosted(ev.Notification) })
	})
	core.On(a.bus, func(ev settings.Changed) {
		a.post(func() { a.settingsChanged(ev.Old, ev.New) })
	})
	core.On(a.bus, func(core.LogAppended) {
		// Many lines may come at once: one update for all of them.
		if a.logsDirty.CompareAndSwap(false, true) {
			run := func() {
				a.logsDirty.Store(false)
				a.logsRev.Set(a.logsRev.Peek() + 1)
			}
			if a.win == nil && a.postQueue == nil {
				if mc := a.mainCtx.Load(); mc != nil {
					mc.Post(run)
					return
				}
			}
			a.post(run)
		}
	})
	a.applyLocale()
}

// connectShell adds what only the real app has: log files in logDir (the
// Go log package writes there too), the app's version, the system
// language and deep links. main calls it before App.Run.
func (a *app) connectShell(logDir string) {
	a.logDir = logDir // Settings → Storage, Diagnostics
	if logDir != "" {
		// The lines written before the files (the Keychain's reads at
		// start, diagnostics.go) move to the files' ring.
		early := a.logs.Tail(math.MaxInt, "") // newest first
		a.logs.Close()
		a.logs = logs.New(logs.Options{Dir: logDir, Bus: a.bus, Redact: redact.Text}) // keys, tokens, proxy passwords out (family spec §13)
		a.preloadLogHistory(logDir)                                                   // logs_history.go: the earlier runs' lines
		for i := len(early) - 1; i >= 0; i-- {
			a.logs.Append(early[i])
		}
		log.SetOutput(io.MultiWriter(os.Stderr, a.logs.Writer("app")))
	}
	mygo.App.OnOpenURL(func(u string) { a.post(func() { a.openURL(u) }) })
}

// closeShell waits for the notifications to be saved and flushes the
// logs; it runs on quit.
func (a *app) closeShell() {
	a.notes.Close()
	a.logs.Close()
}

// navigate goes to a router path ("/models"); it does nothing when that
// page shows already. "/settings/general" opens the settings dialog at
// that section, over the page, and "/settings" at the section shown last;
// any other path closes it.
func (a *app) navigate(path string) {
	if to, ok := movedPaths[path]; ok {
		path = to
	}
	if path == "/settings" || path == "/settings/" {
		path = "/settings/" + a.lastSettings
	}
	if rest, ok := strings.CutPrefix(path, "/settings/"); ok && rest != "" {
		a.lastSettings, _, _ = strings.Cut(rest, "/")
		a.openSettings("/" + rest)
		return
	}
	a.settingsOpen.Set(false)
	if path == a.router.Path() {
		a.syncNav()
		return
	}
	a.router.Push(path)
	a.syncNav()
	a.pageShown(path) // pages.go
}

// showPage goes to a page by name ("home", "history", "logs",
// "settings"). Other areas navigate only through it (and read
// currentPage).
func (a *app) showPage(name string) { a.navigate("/" + name) }

// currentPage is the name of the page shown: the first part of its path.
func (a *app) currentPage() string { return section(a.router.Path())[1:] }

// section is the first part of a path: "/settings/models" → "/settings".
func section(path string) string {
	if i := strings.IndexByte(path[1:], '/'); i >= 0 {
		return path[:i+1]
	}
	return path
}

// openWindow opens the main window; it runs in App.WhenReady. Opened
// at login, with the menu bar icon and "Keep running when the window
// closes" on, Auralink starts in the menu bar: the window waits hidden.
func (a *app) openWindow() {
	a.version = mygo.App.Version()
	a.systemLocale = systemLanguage() // settings_locale.go
	a.hasMenu = true
	a.applyLocale() // the system's language, unless the settings name one
	a.buildMenu()
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:          "Auralink",
		Width:          windowWidth,
		Height:         windowHeight,
		MinWidth:       windowMinWidth,
		MinHeight:      windowMinHeight,
		StateKey:       "main",
		TitleBarStyle:  mygo.TitleBarHiddenInset,
		TitleBarHeight: titleBarHeight,
		Content:        ui.View(a.view),
		Hidden:         startHidden(mygo.App.WasOpenedAtLogin(), a.prefs.General),
	})
	a.maybeOnboard()    // onboarding.go: the setup guide, on the first start
	a.syncOpenAtLogin() // shell_settings.go
}

// startHidden says whether the window waits hidden at start: opened at
// login, when Auralink stays in the menu bar.
func startHidden(atLogin bool, g settings.General) bool {
	return atLogin && g.MenuBar && g.CloseToTray
}

func (a *app) view() {
	c := ui.Current()
	a.mainCtx.Store(c)
	a.applyTheme()
	ui.Effect(func() {
		a.themeSig.Get()
		a.applyTheme()
	})
	ui.Effect(func() {
		a.toastSig.Get()
		for _, m := range a.toasts {
			c.Toast(m)
		}
		a.toasts = nil
	})
	ui.Watch(func() string { return section(a.router.Path()) }, func(p, _ string) {
		if p != a.navShown {
			a.navShown = p
			a.nav.Set(p)
		}
	})

	ui.Dynamic(func() {
		a.uiEpoch.Get()
		t := c.Theme()
		if a.win == nil || a.prefs.Appearance.ReduceMotion {
			// Tests and snapshots show every change at once, as does the
			// user's Reduce motion.
			c.DisableAnimations()
		}
		a.shortcuts()
		a.syncNav()

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			a.sidebarFrame(func() { // shell_nav.go: the sidebar or the icon rail
				a.pages()
				ui.Show(
					func() bool { return a.logsPanel.Get() && section(a.router.Path()) != "/logs" },
					func() {
						ui.Divider()
						ui.Column().Key("logs-panel").Style(
							s.Height(func() float32 {
								wh := c.Size().Get().Height
								return min(px(t, a.logsHeight), max(px(t, 120), wh/2-px(t, sp6)))
							}),
							s.NoShrink(true),
						).Children(func() {
							a.logsView(true)
						})
					},
				)
			})
		})
		a.settingsDialog() // shell_settings.go
		a.updatePanel()    // updates_view.go: over Settings, whose About asks for it
		a.historyDialog()
		a.onboarding()         // onboarding_view.go
		a.providerDialogView() // providers_dialog.go: over the page and the setup guide
		a.palette()
		a.shortcutSheet()
		a.toastsView() // last: over dialogs too
	})
}

// toastsView gives the toasts their place and look: small ink toasts in
// the middle of the page's header (between its title and its actions,
// where it is empty), centred over the page; more stack under it. At the
// window's bottom (MyGo's place) they covered the bars and cards there.
// While the Settings dialog shows, they go to the foot of the dialog
// instead.
func (a *app) toastsView() {
	c := ui.Current()
	t := c.Theme()
	ui.ToastViewportBase(
		func(vp ui.Element) {
			vp.Style(
				s.Align(s.Center),
				s.AlignSelf(s.Center),
				s.Gap(px(t, sp2)),
				s.Dynamic(func() s.Attr {
					if a.settingsOpen.Get() {
						// Over the Settings dialog's foot: its title row is at the top.
						return s.Of(s.Position(s.Absolute), s.Bottom(px(t, sp6+sp8)))
					}
					w := c.Size().Get().Width
					page := a.pageWidth()
					return s.Of(s.Margin(max(px(t, 4), (titleBarHeight-px(t, 36))/2), 0, 0, w-page))
				}),
			)
		},
		func(p ui.ToastParts) {
			p.Root.Style(
				s.Direction(s.Horizontal),
				s.Align(s.Center),
				s.Gap(px(t, sp3)),
				s.Padding(px(t, 9), px(t, 14)),
				s.Radius(px(t, radiusControl)),
				s.MaxWidth(func() float32 { return min(px(t, 480), a.pageWidth()-px(t, sp8)) }),
				s.Background(uiTok.Ink),
				s.TextColor(uiTok.OnInk),
				s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: s.RGBA(0, 0, 0, 0.22)}),
			)
			p.Root.Children(func() {
				ui.Text(p.Title).Style(s.MinWidth(0), s.Shrink(1))
				if p.Action == "" {
					return
				}
				b := p.ActionButton().Style(
					s.Padding(px(t, 3), px(t, 8)),
					s.Radius(px(t, 6)),
					s.TextColor(uiTok.OnInk),
					s.FontWeight(600),
					s.NoShrink(true),
					s.Hover(s.Background(s.LightDark(lightTokens.OnInk.Alpha(0.14), darkTokens.OnInk.Alpha(0.14)))),
				).Label(p.Action)
				b.Children(func() { ui.Text(p.Action).Style(s.SingleLine(true)) })
			})
		},
	)
}

// syncNav makes the sidebar follow the router (Back, deep links, ⌘1…),
// but not undo a choice in the sidebar the router has not seen yet.
func (a *app) syncNav() {
	if p := section(a.router.Path()); p != a.navShown {
		a.navShown = p
		a.nav.Set(p)
	}
}

// showFatal explains, in a dialog, why Auralink cannot start (its library
// did not open), then quits. It runs instead of the app.
func showFatal(err error) {
	log.Print(err)
	mygo.App.WhenReady(func() {
		showLanguage(i18n.SetLocale(systemLanguage())) // settings_locale.go
		go func() {
			dataDir, _ := mygo.App.Path(mygo.PathUserData)
			res, _ := mygo.Dialog.Message(mygo.MessageOptions{
				Type:    mygo.MessageError,
				Title:   "Auralink",
				Message: i18n.T("Auralink cannot open its library"),
				Detail: i18n.T("Your history, dictionary and settings are kept in a database in %s. It could not be opened: %v", dataDir, err) +
					"\n\n" + i18n.T("If a newer Auralink created it, use that version. Nothing was changed."),
				Buttons: []string{i18n.T("Quit"), i18n.T("Show the folder")},
			})
			if res.Button == 1 {
				mygo.Shell.OpenPath(dataDir)
			}
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
