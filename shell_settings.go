package main

// Settings: the settings service seen from the UI (a snapshot in
// a.prefs, kept by settings.Changed), the language and the theme they
// drive, and the settings dialog (⌘,) with its sections under
// /settings/{section}. The dialog is AudioSmith's, with the sections
// every app of the family has and Auralink's own: Audio
// (settings_audio.go), Overlay style (settings_overlay.go) and the table
// of Shortcuts (settings_shortcuts.go). The features' own settings live
// on their pages (Transcribe, Translate, Rewrite…).

import (
	"context"
	"reflect"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/settings"
)

// settingsState is the settings dialog's sections' view state, embedded
// in app: each section keeps its own struct in its file.
type settingsState struct {
	storageState  // settings_storage.go
	networkState  // settings_network.go
	aboutState    // settings_about.go
	feedbackState // feedback_page.go
	settingsForm  // shell_settings.go: the controls that edit a setting
}

// settingsForm is the settings pages' view state: the controls bind to
// these signals, and their changes go to the service.
type settingsForm struct {
	systemLocale string // mygo.App.Locale(), read when the window opens

	language     *ui.Signal[string] // label
	mainLanguage *ui.Signal[string] // label
	theme        *ui.Signal[int]
	scale        *ui.Signal[int]
	reduceMotion *ui.Signal[bool]
	menuBar      *ui.Signal[bool]
	closeToTray  *ui.Signal[bool]
	openAtLogin  *ui.Signal[bool]
	proxyMode    *ui.Signal[string] // label
	proxy        *ui.Signal[string] // custom proxy
	keepHistory  *ui.Signal[bool]
	keepAudio    *ui.Signal[bool]
	logText      *ui.Signal[bool]
	sounds       *ui.Signal[bool]
	skipSilence  *ui.Signal[bool] // !Audio.VAD.Off
	cleanSound   *ui.Signal[bool] // !Audio.Clean.Off
	muteOutput   *ui.Signal[bool] // Audio.MuteOn()
	sidebar      *ui.Signal[int]  // automatic, names and icons, icons only (settings_appearance.go)
	ovStyle      overlayForm      // settings_overlay.go

	clearHistoryAsk *ui.Signal[bool] // Privacy's Clear the history… dialog
	// loginIs is whether macOS opens Auralink at login, as last read or
	// set: the setting changes it only when they differ.
	loginIs bool
}

func (a *app) initSettingsForm() {
	f := &a.settingsForm
	if f.language != nil {
		return
	}
	f.language = ui.NewSignal("")
	f.mainLanguage = ui.NewSignal("")
	f.theme = ui.NewSignal(0)
	f.scale = ui.NewSignal(0)
	f.reduceMotion = ui.NewSignal(false)
	f.menuBar = ui.NewSignal(false)
	f.closeToTray = ui.NewSignal(false)
	f.openAtLogin = ui.NewSignal(false)
	f.proxyMode = ui.NewSignal("")
	f.proxy = ui.NewSignal("")
	f.keepHistory = ui.NewSignal(false)
	f.keepAudio = ui.NewSignal(false)
	f.logText = ui.NewSignal(false)
	f.sounds = ui.NewSignal(false)
	f.skipSilence = ui.NewSignal(false)
	f.cleanSound = ui.NewSignal(false)
	f.muteOutput = ui.NewSignal(false)
	f.sidebar = ui.NewSignal(0)
	f.clearHistoryAsk = ui.NewSignal(false)
	a.initOverlayForm()
}

// settingsSection is a section of the settings dialog.
type settingsSection struct{ id, title, en string }

func settingsSections() []settingsSection {
	return []settingsSection{
		{"general", i18n.T("General"), "General language menu bar login"},
		{"permissions", i18n.T("Permissions"), "Permissions microphone accessibility privacy"},
		{"audio", i18n.T("Audio"), "Audio microphone input device sounds silence"},
		{"overlay", i18n.T("Overlay style"), "Overlay style position opacity corners recording pill"},
		{"shortcuts", i18n.T("Shortcuts"), "Shortcuts hotkeys keys fn"},
		{"appearance", i18n.T("Appearance"), "Appearance theme size sidebar"},
		{"network", i18n.T("Network"), "Network proxy"},
		{"privacy", i18n.T("Privacy"), "Privacy history audio logs"},
		{"storage", i18n.T("Storage"), "Storage disk data folder reset"},
		{"feedback", i18n.T("Feedback"), "Feedback bug report support contact"},
		// "About" in English: "Diagnostics and about" does not fit the
		// column in bold; Chinese keeps 诊断与关于, which does.
		{"about", i18n.X("settings section", "About"), "Diagnostics about version bug report"},
	}
}

// settingsDot: a section has news (Feedback: a reply not read).
func (a *app) settingsDot(id string) bool {
	return id == "feedback" && a.fbUnread() > 0
}

// settingsSectionIcon is a settings section's icon.
func settingsSectionIcon(id string) icons.Icon {
	switch id {
	case "general":
		return icons.Settings
	case "permissions":
		return permissionsIcon
	case "audio":
		return icons.MicrophoneLarge
	case "overlay":
		return icons.Monitor
	case "shortcuts":
		return icons.Keyboard
	case "appearance":
		return icons.Pallete2
	case "network":
		return icons.WiFiRouterMinimalistic
	case "privacy":
		return icons.ShieldCheck
	case "storage":
		return icons.Database
	case "feedback":
		return icons.ChatRoundDots
	}
	return icons.InfoCircle
}

// updateSettings changes the settings: at once in the snapshot, and in
// the service (saved in the background, then announced with Changed).
// fn must only set fields, as it runs on both.
func (a *app) updateSettings(fn func(*settings.Settings)) {
	fn(&a.prefs)
	st := a.settings
	a.async(func() {
		if err := st.Update(context.Background(), fn); err != nil {
			a.post(func() { a.toast(i18n.T("Could not save the settings: %v", err)) })
		}
	})
}

// settingsChanged applies saved settings to the app.
func (a *app) settingsChanged(old, new settings.Settings) {
	a.prefs = new
	if old.General.Language != new.General.Language {
		a.applyLocale()
		a.uiEpoch.Set(a.uiEpoch.Peek() + 1)
	}
	if old.Appearance.Theme != new.Appearance.Theme || old.Appearance.Scale != new.Appearance.Scale {
		a.themeSig.Set(a.themeSig.Peek() + 1)
		if a.fbWin != nil {
			a.fbWin.Invalidate()
		}
	}
	if old.Appearance.Scale != new.Appearance.Scale || old.Appearance.ReduceMotion != new.Appearance.ReduceMotion {
		a.uiEpoch.Set(a.uiEpoch.Peek() + 1)
	}
	if old.Network.Proxy != new.Network.Proxy {
		a.loadProxyInfo()
	}
	if old.General.MenuBar != new.General.MenuBar {
		a.applyTray() // tray.go
	}
	if old.Updates.BetaOn(a.version) != new.Updates.BetaOn(a.version) {
		a.applyBeta()    // updates.go
		a.syncManifest() // family.go: the update channel
	}
	if !reflect.DeepEqual(old.AppEnhancement, new.AppEnhancement) {
		a.syncTrees() // appenhance.go
	}
	if !reflect.DeepEqual(old.Features, new.Features) {
		a.syncHotkeys()                // session_hotkeys.go
		a.buildTrayMenu()              // the shortcuts it shows
		a.stampShortcuts(old.Features) // family.go: the manifest's shortcuts
	}
	if old.General.LaunchAtLogin != new.General.LaunchAtLogin && new.General.LaunchAtLogin != a.loginIs && a.hasMenu {
		on := new.General.LaunchAtLogin
		go func() {
			err := mygo.App.SetOpenAtLogin(on)
			a.post(func() {
				if err != nil {
					a.toast(i18n.T("Could not change opening at login: %v", err))
					return
				}
				a.loginIs = on
			})
		}()
	}
	if old.Overlay != new.Overlay {
		a.overlayRestyle() // overlay.go
	}
	a.historySettingsChanged(old, new) // history_cleanup.go
	// The problems' cards: the services may have changed, or the language
	// of their text (shell_notices.go).
	a.checkServices()
	a.checkHelper()
	a.loadSettingsForm()
	a.bump()
}

// applyTheme sets the window's theme from the appearance settings: a
// forced light or dark theme (or system light/dark pair), the UI scale,
// which grows the text and the spacing (sizes of our own scale with px),
// and the design tokens (ui_tokens.go) over MyGo's colours.
func (a *app) applyTheme() {
	c := ui.Current()
	ap := a.prefs.Appearance
	makeThemed := func(base *ui.Theme) *ui.Theme {
		th := *base
		if sc := c.Preferences().TextScale; sc > 0 {
			th.FontSize *= sc
		}
		if sc := float32(ap.Scale); sc > 0 && sc != 1 {
			th.FontSize *= sc
			th.Spacing = th.Space(1) * sc
		}
		styleTheme(&th)
		return &th
	}
	switch ap.Theme {
	case "light":
		c.SetTheme(makeThemed(ui.LightTheme()))
	case "dark":
		c.SetTheme(makeThemed(ui.DarkTheme()))
	default:
		c.SetThemes(makeThemed(ui.LightTheme()), makeThemed(ui.DarkTheme()))
	}
}

func proxyOptions() []string {
	return []string{i18n.T("Automatic (system proxy)"), i18n.T("None"), i18n.T("Custom…")}
}

var scaleLabels = []string{"90%", "100%", "110%", "125%"}

// loadSettingsForm sets the controls from a.prefs.
func (a *app) loadSettingsForm() {
	a.initSettingsForm()
	s := a.prefs
	f := &a.settingsForm
	lang := languageOptions()[0]
	for i, tag := range i18n.Supported() {
		if tag == s.General.Language {
			lang = languageOptions()[i+1]
		}
	}
	f.language.Set(lang)
	mainLang := mainLanguageOptions()[0]
	if i := slices.Index(mainLanguages, s.General.MainLanguage); i >= 0 {
		mainLang = mainLanguageOptions()[i+1]
	}
	f.mainLanguage.Set(mainLang)
	f.theme.Set(max(0, slices.Index(settings.Themes, s.Appearance.Theme)))
	f.scale.Set(max(0, slices.Index(settings.Scales, s.Appearance.Scale)))
	f.reduceMotion.Set(s.Appearance.ReduceMotion)
	f.menuBar.Set(s.General.MenuBar)
	f.closeToTray.Set(s.General.CloseToTray)
	f.openAtLogin.Set(s.General.LaunchAtLogin)
	px := proxyOptions()
	switch s.Network.Proxy {
	case "":
		f.proxyMode.Set(px[0])
	case settings.ProxyDirect:
		f.proxyMode.Set(px[1])
	default:
		f.proxyMode.Set(px[2])
		f.proxy.Set(s.Network.Proxy)
	}
	f.keepHistory.Set(s.Privacy.KeepHistory)
	f.keepAudio.Set(s.Privacy.KeepAudio)
	f.logText.Set(s.Privacy.LogText)
	f.sounds.Set(s.Audio.Sounds)
	f.skipSilence.Set(!s.Audio.VAD.Off)
	f.cleanSound.Set(!s.Audio.Clean.Off)
	f.muteOutput.Set(s.Audio.MuteOn())
	f.sidebar.Set(sidebarChoice(s.Appearance))
	a.loadOverlayForm() // settings_overlay.go
}

// syncOpenAtLogin reads whether macOS opens Auralink at login (the user
// may have turned it off in System Settings) and makes the setting say
// so; it runs when the window opens.
func (a *app) syncOpenAtLogin() {
	go func() {
		on := mygo.App.OpenAtLogin()
		a.post(func() {
			a.loginIs = on
			if on != a.prefs.General.LaunchAtLogin {
				a.updateSettings(func(s *settings.Settings) { s.General.LaunchAtLogin = on })
			}
		})
	}()
}

// openSettings shows the settings dialog at a section's path ("/network").
func (a *app) openSettings(sub string) {
	if a.setRouter.Path() != sub || !a.settingsOpen.Peek() {
		a.settingsShown(sub)
	}
	if a.setRouter.Path() != sub {
		a.setRouter.Replace(sub)
	}
	a.settingsOpen.Set(true)
}

// settingsShown runs when the settings dialog goes to a section: sections
// that read something when they show start it here.
func (a *app) settingsShown(sub string) {
	switch sub {
	case "/permissions":
		a.recheckPermissions() // permissions.go
	case "/audio":
		a.loadDevices() // settings_audio.go
	}
}

// shownPath is the path of what shows: the settings dialog's section
// ("/settings/network") while it is open, else the page's.
func (a *app) shownPath() string {
	return ui.Untrack(func() string {
		if a.settingsOpen.Peek() {
			return "/settings" + a.setRouter.Path()
		}
		return a.router.Path()
	})
}

// settingsDialog is Settings (⌘,): a dialog over the page, its sections
// in a column on the left (AudioSmith 0.3: Typeless-style).
func (a *app) settingsDialog() {
	c := ui.Current()
	t := c.Theme()
	ui.DialogBase(a.settingsOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(style.RGBA(0, 0, 0, 0.32)))
		panel.Key("settings-dialog").Style(
			style.Dynamic(func() style.Attr {
				sz := c.Size().Get()
				dw, dh := settingsDialogSize(t, sz.Width, sz.Height)
				return style.Of(style.Width(dw), style.Height(dh))
			}),
			style.Radius(px(t, radiusCard)),
			style.Background(uiTok.Bg),
			style.Overflow(style.Clip),
			style.Shadow(style.BoxShadow{X: 0, Y: 16, Blur: 48, Spread: 0, Color: style.RGBA(0, 0, 0, 0.28)}),
		).Label(i18n.T("Settings"))
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
			// As wide as the longest name: 诊断与关于, Overlay style.
			ui.Column().Style(style.Width(px(t, settingsColumnW)), style.NoShrink(true), style.Background(uiTok.Sidebar)).Children(func() {
				ui.Row().Style(style.Height(px(t, 52)), style.NoShrink(true), style.Align(style.Center), style.Padding(0, px(t, sp4))).Children(func() {
					ui.Text(i18n.T("Settings")).Style(style.FontSize(px(t, fsSection)), style.FontWeight(600), style.SingleLine(true))
				})
				ui.ScrollView().Style(style.Grow(1)).Children(func() {
					ui.Column().Style(style.Padding(0, px(t, sp2), px(t, sp2), px(t, sp2)), style.Gap(px(t, 2))).Children(func() {
						for _, sec := range settingsSections() {
							s := sec
							isSel := func() bool {
								cur := strings.TrimPrefix(a.setRouter.Path(), "/")
								cur, _, _ = strings.Cut(cur, "/")
								return cur == s.id
							}
							b := ui.ButtonBase().Key("settings-"+s.id).Style(
								style.Padding(px(t, 6), px(t, sp2)),
								style.Gap(px(t, sp2)),
								style.Radius(px(t, radiusControl)),
								style.Justify(style.Start),
								style.Hover(style.Background(uiTok.Hover)),
								style.Dynamic(func() style.Attr {
									if isSel() {
										return style.Of(style.Background(uiTok.Pressed), style.Hover(style.Background(uiTok.Pressed))) // chosen first, hovered or not
									}
									return style.Attr{}
								}),
							).Label(s.title).Checked(isSel)
							b.Children(func() {
								ui.Dynamic(func() {
									sel := isSel()
									col := uiTok.Text2
									if sel {
										col = uiTok.Text
									}
									ui.Icon(settingsSectionIcon(s.id).Get(sel)).Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.TextColor(col))
								})
								ui.Text(s.title).Style(
									style.SingleLine(true),
									style.Ellipsis("…"),
									style.MinWidth(0),
									style.Grow(1),
									style.Dynamic(func() style.Attr {
										if isSel() {
											return style.FontWeight(600)
										}
										return style.TextColor(uiTok.G[8])
									}),
								)
								ui.Show(
									func() bool { a.rev.Get(); return a.settingsDot(s.id) },
									func() { statusDot(uiTok.Accent).Tooltip(i18n.T("New reply")) },
								)
							})
							b.OnClick(func() {
								a.navigate("/settings/" + s.id)
							})
						}
					})
				})
			})
			ui.Box().Style(style.Width(1), style.Background(uiTok.Line))
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				a.setRouter.View(func(r *ui.Route) {
					title := ""
					for _, s := range settingsSections() {
						if r.Match("/" + s.id) {
							title = s.title
						}
					}
					ui.Row().Style(style.Height(px(t, 52)), style.NoShrink(true), style.Align(style.Center), style.Padding(0, px(t, sp3), 0, px(t, sp6)), style.Gap(px(t, sp2))).Children(func() {
						ui.Text(title).Style(style.FontSize(px(t, fsSection)), style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Grow(1))
						iconButton(icons.Close, i18n.T("Close")).Key("settings-close").OnClick(func() {
							a.settingsOpen.Set(false)
						})
					})
					ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
						ui.Column().Style(style.Padding(px(t, sp1), px(t, sp6), px(t, sp6), px(t, sp6)), style.Gap(px(t, sp4)), style.MaxWidth(px(t, settingsContentMaxW))).Children(func() {
							a.settingsSection(r)
						})
					})
				}).Style(style.Grow(1), style.MinHeight(0))
			})
		})
	})
}

// The settings dialog's size: settingsMaxW × settingsMaxH at most, and
// at least a margin of 5% of the window (6% of its height), sp6 at the
// least, around it: 640×420 in the 800×520 window, 612×387 in the
// smallest. Its column of sections is settingsColumnW wide, its content
// settingsContentMaxW at most (it is narrower in the default window).
const (
	settingsMaxW        = 640
	settingsMaxH        = 420
	settingsColumnW     = 176
	settingsContentMaxW = 600
)

func settingsDialogSize(t *ui.Theme, w, h float32) (dw, dh float32) {
	mx := max(px(t, sp6), w*0.05)
	my := max(px(t, sp6), h*0.06)
	return min(w-2*mx, px(t, settingsMaxW)), min(h-2*my, px(t, settingsMaxH))
}

// settingsSection builds the section of the settings dialog r shows.
func (a *app) settingsSection(r *ui.Route) {
	sections := map[string]func(){
		"general":     a.generalSettings,
		"permissions": a.permissionsSettings, // permissions.go
		"audio":       a.audioSettings,       // settings_audio.go
		"overlay":     a.overlaySettings,     // settings_overlay.go
		"shortcuts":   a.shortcutsSettings,   // settings_shortcuts.go
		"appearance":  a.appearanceSettings,
		"network":     a.networkSettings, // settings_network.go
		"privacy":     a.privacySettings, // settings_privacy.go
		"storage":     a.storageSettings, // settings_storage.go
		"feedback":    a.feedbackSection, // feedback_view.go
		"about":       a.aboutSettings,   // settings_about.go
	}
	for _, s := range settingsSections() {
		if r.Match("/" + s.id) {
			r.Title(s.title)
			a.lastSettings = s.id
			sections[s.id]()
			return
		}
	}
	ui.Text(i18n.T("There is no page at %s.", a.shownPath())).Style(style.TextColor(style.Palette.TextMuted))
}
