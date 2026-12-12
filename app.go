package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// app is Auralink's UI state: the view state of every page, and handles
// to the domain (the library, the helper). Every field is read and
// written on the main thread: work on other goroutines reaches it through
// post.
//
// Each area keeps its fields in a struct of its own, embedded here, in the
// file of its area (docs/architecture.md):
//
//	shellState        shell.go        window chrome, navigation, notifications, logs
//	settingsState     shell_settings.go  the settings dialog's sections
//	helperLink        helperlink.go   the Swift helper's supervisor and status
//	trayState         tray.go         the menu bar icon
//	permissionsState  permissions.go  Settings → Permissions
//	providersState    providers_page.go  the Model services page
//	sessionState      session_link.go  sessions, shortcuts, the answer card
//	overlayState      overlay.go      the recording overlay
//	transcribeState   feature_page.go  the feature pages (Transcribe, Translate, Rewrite)
//	historyState      history_page.go the History page
//	appEnhanceState   appenhance.go   App enhancement: the groups, address reads, the page
//	dictionaryState   dictionary_page.go  the Dictionary page
//	homeState         home_page.go    Home: readiness, today, recent results
//	onboardingState   onboarding.go   the setup guide
//	audioState        settings_audio.go   Settings → Audio, the recording's sounds
//	soundsState       settings_sounds.go  the sounds' presets and previews
//	muteState         mute_link.go    the system's output, muted while recording
//	updateState       updates.go      the updater, an update installed while running
//	familyState       family.go       the ActNow family: the other apps, shared settings
//
// Add fields to your area's struct, not here.
type app struct {
	win      *mygo.Window // nil in tests
	toasts   []string     // drained by the view's effect
	toastSig *ui.Signal[int]
	rev      *ui.Signal[int] // bumped on state mutations from post / async / handlers
	// live is bumped instead of rev for what changes many times a second
	// while a try records (the levels, the clock, the live text): only
	// the views of these read it, the pages around them stay built
	// (a Stop pressed as the page is built again is lost).
	live *ui.Signal[int]
	lib  *library
	// postQueue replaces the window's queue in tests that run real
	// goroutines (the helper's supervisor): they pump it on the test's
	// goroutine. nil: post runs fn at once (other tests).
	postQueue func(func())
	events    // events.go: the observers of sessions and the history

	shellState
	settingsState
	helperLink
	trayState
	permissionsState
	providersState
	sessionState
	overlayState
	transcribeState
	historyState
	appEnhanceState
	appIconsState
	dictionaryState
	homeState
	onboardingState
	audioState
	soundsState
	muteState
	updateState
	familyState
}

func newApp(lib *library, h *helperHost) *app {
	a := &app{
		lib:        lib,
		rev:        ui.NewSignal(0),
		live:       ui.NewSignal(0),
		toastSig:   ui.NewSignal(0),
		shellState: newShellState(),
	}
	a.connectEvents() // events.go: who hears of sessions and the history
	a.helperLink.host = h
	a.openShell(lib)
	a.openPermissions()
	a.openProviders()
	a.openAppEnhancement()  // appenhance.go
	a.openAudio()           // settings_audio.go
	a.openHistorySettings() // history_cleanup.go: the recordings folder, the clean-up
	return a
}

// bump notifies reactive bindings that depend on app state.
func (a *app) bump() {
	if a.rev != nil {
		a.rev.Set(a.rev.Peek() + 1)
	}
}

// bumpLive notifies the views of a recording's live state (live).
func (a *app) bumpLive() {
	if a.live != nil {
		a.live.Set(a.live.Peek() + 1)
	}
}

// post runs fn on the main thread and notifies reactive bindings; directly in tests.
func (a *app) post(fn func()) {
	a.postRun(func() {
		fn()
		a.bump()
	})
}

// postRun runs fn on the main thread, as post, notifying nothing: fn
// bumps what it changed.
func (a *app) postRun(run func()) {
	if a.win == nil {
		if a.postQueue != nil {
			a.postQueue(run)
			return
		}
		run()
		return
	}
	a.win.Update(run)
}

// postBG is post for callbacks that always fire on a background goroutine
// even in synchronous tests (bus/outmute/timers): when a Tester is mounted
// without a postQueue, route through its Context.Post so reactive writes
// stay on the UI thread.
func (a *app) postBG(fn func()) {
	if a.win == nil && a.postQueue == nil {
		if mc := a.mainCtx.Load(); mc != nil {
			mc.Post(func() {
				fn()
				a.bump()
			})
			return
		}
	}
	a.post(fn)
}

// async runs fn on a goroutine; in tests (no window) at once, so that
// views see its results without waiting.
func (a *app) async(fn func()) {
	if a.win == nil {
		fn()
		return
	}
	go fn()
}

// toast shows msg (already translated) as a toast.
func (a *app) toast(msg string) {
	a.toasts = append(a.toasts, msg)
	if a.toastSig != nil {
		a.toastSig.Set(a.toastSig.Peek() + 1)
	}
}

// quit releases what the app holds; it runs in App.OnQuit, before the
// library closes.
func (a *app) quit() {
	a.closeSessions() // session_link.go
	a.closeOverlay()  // overlay.go
	a.closeTray()
	a.closeMute() // mute_link.go: the output back before the helper goes
	a.closeFamily()
	a.stopUpdates()   // updates.go
	a.closeFeedback() // feedback.go
	a.stopHelper()
	a.closeShell()
}
