package main

// Settings → General (shell_settings.go): the app's language, the main and
// other languages, the menu bar and opening at login.

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/lang"
	"github.com/hehehai/Auralink/internal/session"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/uitext"
	asettings "github.com/hehehai/actnowkit/settings"
)

func (a *app) generalSettings() {

	t := viewTheme()
	sectionTitle(i18n.T("Languages"))
	settingRow("language", i18n.T("App language"), i18n.T("The language of Auralink's own text. Following the system uses English unless the system's language is supported."), func() {
		opts := languageOptions()
		ui.Select(a.settingsForm.language, opts).Key("language-select").Label(i18n.T("App language")).Style(style.Width(px(t, 220))).OnChange(func() {
			val := a.settingsForm.language.Peek()
			tag := ""
			if i := slices.Index(opts, val); i > 0 {
				tag = i18n.Supported()[i-1]
			}
			a.setShared(asettings.KeyLanguage, tag) // family_settings.go
		})
	})
	a.sharedNote(asettings.KeyLanguage)
	settingRow("main-language", i18n.T("Main language"), i18n.T("The language you mostly speak and write. Clean-up keeps your text in it; Translate writes in English, or in Chinese when this is English, unless the Translate page says otherwise."), func() {
		opts := mainLanguageOptions()
		ui.Select(a.settingsForm.mainLanguage, opts).Key("main-language-select").Label(i18n.T("Main language")).Style(style.Width(px(t, 220))).OnChange(func() {
			val := a.settingsForm.mainLanguage.Peek()
			code := ""
			if i := slices.Index(opts, val); i > 0 {
				code = mainLanguages[i-1]
			}
			a.setMainLanguage(code)
		})
	})
	a.otherLanguagesRow()

	sectionTitle(i18n.T("Menu bar and login"))
	settingRow("menu-bar", i18n.T("Show in the menu bar"), i18n.T("An icon in the menu bar to start a transcription, see the last result and open Auralink."), func() {
		ui.Switch(a.settingsForm.menuBar, "").Key("menu-bar-switch").Label(i18n.T("Show in the menu bar")).OnChange(func() {
			on := a.settingsForm.menuBar.Peek()
			a.updateSettings(func(s *settings.Settings) { s.General.MenuBar = on })
		})
	})
	settingRow("close-to-tray", i18n.T("Keep running when the window closes"), i18n.T("Closing the window leaves Auralink in the menu bar, so its shortcuts keep working. Quit from the menu bar icon or with ⌘Q."), func() {
		ui.Switch(a.settingsForm.closeToTray, "").Key("close-to-tray-switch").Label(i18n.T("Keep running when the window closes")).Disabled(func() bool {
			return !a.settingsForm.menuBar.Get()
		}).OnChange(func() {
			on := a.settingsForm.closeToTray.Peek()
			a.updateSettings(func(s *settings.Settings) { s.General.CloseToTray = on })
		})
	})
	settingRow("open-at-login", i18n.T("Open at login"), "", func() {
		ui.Switch(a.settingsForm.openAtLogin, "").Key("open-at-login-switch").Label(i18n.T("Open at login")).OnChange(func() {
			on := a.settingsForm.openAtLogin.Peek()
			a.updateSettings(func(s *settings.Settings) { s.General.LaunchAtLogin = on })
		})
	})

	sectionTitle(i18n.T("Getting started"))
	a.onboardingRow() // onboarding.go
}

// setMainLanguage sets the main language (a lang code, "" = the app's)
// and takes it off the other languages.
func (a *app) setMainLanguage(code string) {
	a.updateSettings(func(s *settings.Settings) {
		s.General.MainLanguage = code
		s.General.OtherLanguages = withoutLanguage(s.General.OtherLanguages, session.MainLanguage(*s, i18n.Locale()))
	})
}

// otherLanguagesRow is General → Other languages: the languages the user
// mixes in, as chips with ×, and Add (a menu of the languages left).
func (a *app) otherLanguagesRow() {

	t := viewTheme()
	settingRow("other-languages", i18n.T("Other languages"), i18n.T("Languages you mix into what you say and write. Clean-up keeps them as they are instead of translating them into your main language."), func() {
		ui.Dynamic(func() {
			a.rev.Get()
			main := lang.Canonical(session.MainLanguage(a.prefs, i18n.Locale()))
			others := withoutLanguage(a.prefs.General.OtherLanguages, main)
			for _, code := range others {
				cd := code
				label := uitext.LangLabel(cd)
				ui.Row().Key("other-lang-"+cd).Style(style.Gap(px(t, 2)), style.Align(style.Center), style.Padding(px(t, 2), px(t, 2), px(t, 2), px(t, 10)), style.Radius(px(t, radiusControl)), style.Background(uiTok.Hover), style.NoShrink(true)).Children(func() {
					ui.Text(label).Style(style.FontSize(px(t, fsCaption)), style.SingleLine(true))
					b := ui.ButtonBase().Key("remove").Style(
						style.Width(px(t, 20)),
						style.Height(px(t, 20)),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.Radius(px(t, 4)),
						style.Hover(style.Background(uiTok.Pressed)),
					).Label(i18n.T("Remove %s", label)).Tooltip(i18n.T("Remove"))
					b.Children(func() {
						ui.Icon(icons.Close.Linear).Style(style.Width(px(t, 12)), style.Height(px(t, 12)), style.TextColor(uiTok.Text2))
					})
					b.OnClick(func() {
						a.updateSettings(func(s *settings.Settings) { s.General.OtherLanguages = withoutLanguage(s.General.OtherLanguages, cd) })
					})
				})
			}
			var left []string
			for _, code := range mainLanguages {
				if lang.Canonical(code) != main && !slices.ContainsFunc(others, func(o string) bool { return lang.Canonical(o) == lang.Canonical(code) }) {
					left = append(left, code)
				}
			}
			if len(left) == 0 {
				return
			}
			dropButton(icons.Add, i18n.T("Add a language")).Key("other-lang-add").Style(style.NoShrink(true)).Menu(func(m *ui.Menu) {
				for _, code := range left {
					cd := code
					m.Item(uitext.LangLabel(cd)).OnClick(func() {
						a.updateSettings(func(s *settings.Settings) {
							if !slices.Contains(s.General.OtherLanguages, cd) {
								s.General.OtherLanguages = append(slices.Clone(s.General.OtherLanguages), cd)
							}
						})
					})
				}
			})
		})
	})
}

// withoutLanguage is list without code (in any spelling: "zh", "zh-Hans").
func withoutLanguage(list []string, code string) []string {
	c := lang.Canonical(code)
	return slices.DeleteFunc(slices.Clone(list), func(x string) bool { return x == code || c != "" && lang.Canonical(x) == c })
}
