package main

// Settings → Appearance: the sidebar's layout (from AudioSmith), with an
// automatic one: icons only while the window is narrow (shell_nav.go).

import (
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/settings"
)

// sidebarRow chooses the sidebar's layout: automatic, names and icons,
// icons only.
func sidebarChoice(ap settings.Appearance) int {
	switch {
	case ap.Rail:
		return 2
	case ap.RailChosen:
		return 1
	}
	return 0
}

func (a *app) sidebarRow() {
	f := &a.settingsForm
	settingRow("sidebar-style", i18n.T("Sidebar"), i18n.T("Icons only leaves more room for the pages; their names show when the pointer rests on them. Automatic shows icons only while the window is narrow."), func() {
		ui.Segmented(f.sidebar, i18n.T("Automatic"), i18n.T("Names and icons"), i18n.T("Icons only")).Key("sidebar-seg").Label(i18n.T("Sidebar")).OnChange(func() {
			v := f.sidebar.Peek()
			if v == 0 {
				a.updateSettings(func(s *settings.Settings) { s.Appearance.Rail, s.Appearance.RailChosen = false, false })
				a.bump()
				return
			}
			a.setRail(v == 2)
		})
	})
}

func (a *app) appearanceSettings() {
	settingRow("theme", i18n.T("Theme"), "", func() {
		ui.Segmented(a.theme, i18n.T("System"), i18n.T("Light"), i18n.T("Dark")).Key("theme-seg").Label(i18n.T("Theme")).OnChange(func() {
			v := a.theme.Peek()
			theme := settings.Themes[v]
			a.updateSettings(func(s *settings.Settings) { s.Appearance.Theme = theme })
		})
	})
	settingRow("scale", i18n.T("Interface size"), i18n.T("Scales text and spacing."), func() {
		ui.Segmented(a.scale, scaleLabels...).Key("scale-seg").Label(i18n.T("Interface size")).OnChange(func() {
			v := a.scale.Peek()
			scale := settings.Scales[v]
			a.updateSettings(func(s *settings.Settings) { s.Appearance.Scale = scale })
		})
	})
	a.sidebarRow() // settings_appearance.go
	settingRow("motion", i18n.T("Reduce motion"), i18n.T("Pages and panels change without animating. The system's setting is followed too."), func() {
		ui.Switch(a.reduceMotion, "").Key("motion-switch").Label(i18n.T("Reduce motion")).OnChange(func() {
			on := a.reduceMotion.Peek()
			a.updateSettings(func(s *settings.Settings) { s.Appearance.ReduceMotion = on })
		})
	})
}
