package main

// The updater's views (updates.go): the sidebar's "update available" line
// (a button on the rail), the update panel, Settings → About → Updates,
// and the changelog's history.

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/uitext"
	akup "github.com/hehehai/actnowkit/updates"
)

// downloadURL is where a copy that cannot update itself gets the newest.
const downloadURL = "https://actnow.dev/download/auralink"

// updateLine is the sidebar's line while there is something to do: an
// update to install, its download, the restart to finish it ("" none).
func (a *app) updateLine() string {
	if a.upd == nil || a.updSt.Release == nil {
		return ""
	}
	switch a.updSt.Phase {
	case akup.Available:
		return i18n.T("Update available")
	case akup.Downloading:
		return i18n.T("Updating… %s", updatePercent(a.updSt.Fraction()))
	case akup.Ready:
		return i18n.T("Restart to update")
	}
	return ""
}

// updateEntry is the update line at the sidebar's foot, above Settings: a
// click opens the panel.
func (a *app) updateEntry() {

	t := viewTheme()
	ui.Dynamic(func() {
		a.rev.Get()
		text := a.updateLine()
		if text == "" {
			return
		}
		tip := i18n.T("Auralink %s is available", a.updSt.Release.Version)
		b := ghostBase().Key("nav-update").Style(s.Padding(px(t, 6), px(t, sp2)), s.Gap(px(t, sp2)), s.Justify(s.Start)).Label(text).Tooltip(tip)
		b.Children(func() {
			ui.Icon(icons.DownloadMinimalistic.Linear).Style(s.Width(px(t, 16)), s.Height(px(t, 16)), s.TextColor(uiTok.AccentInk))
			ui.Text(text).Style(s.TextColor(uiTok.AccentInk), s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
			ui.Box().Style(s.Width(px(t, 7)), s.Height(px(t, 7)), s.Radius(px(t, 4)), s.Background(uiTok.Accent), s.NoShrink(true))
		})
		b.OnClick(func() {
			a.updPanel = true
			a.bump()
		})
	})
}

// updateRailButton is the update line on the rail: the download icon with
// a dot.
func (a *app) updateRailButton() {
	ui.Dynamic(func() {
		a.rev.Get()
		text := a.updateLine()
		if text == "" {
			return
		}
		a.railButton(
			"rail-update",
			icons.DownloadMinimalistic,
			text,
			func() string { return text },
			func() bool { return false },
			func() string { return "update" },
			func() { a.updPanel = true; a.bump() },
		)
	})
}

// updatePercent is a fraction as "42%".
func updatePercent(f float64) string { return fmt.Sprintf("%d%%", int(f*100+0.5)) }

// updatePanel is the update panel (a dialog): the version, its notes, and
// what can be done in the phase it is in.
func (a *app) updatePanel() {
	c := ui.Current()
	t := c.Theme()
	ui.Dynamic(func() {
		a.rev.Get()
		if !a.updPanel || a.upd == nil {
			return
		}
		st := a.updSt
		title, sub := i18n.T("Software update"), ""
		if st.Release != nil {
			title = i18n.T("Auralink %s is available", st.Release.Version)
			sub = i18n.T("You have %s", uitext.OrDash(a.version))
			if !st.Release.Date.IsZero() {
				sub += " · " + i18n.Date(st.Release.Date)
			}
			switch st.Phase {
			case akup.Downloading:
				title = i18n.T("Downloading Auralink %s", st.Release.Version)
			case akup.Ready:
				title = i18n.T("Auralink %s is installed", st.Release.Version)
			}
		}
		open := ui.NewSignal(true)
		ui.Watch(func() bool { return open.Get() }, func(on, _ bool) {
			if !on && a.updPanel {
				a.updPanel = false
				if st.Phase == akup.UpToDate || st.Phase == akup.Failed {
					a.upd.Dismiss()
				}
				a.bump()
			}
		})
		dialogFrame("upd-panel", open, title, sub, px(t, 560), func() { a.updatePanelBody() }, func() { a.updatePanelFooter() })
	})
}

func (a *app) updatePanelBody() {

	t := viewTheme()
	st := a.updSt
	switch st.Phase {
	case akup.Checking, akup.Idle:
		ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
			ui.Spinner()
			ui.Text(i18n.T("Checking for updates…")).Style(s.TextColor(uiTok.Text2))
		})
		return
	case akup.Disabled:
		ui.Text(i18n.T("This copy cannot update itself: it is a development build, or it is in a folder Auralink cannot write to. Move Auralink to Applications.")).Style(s.TextColor(uiTok.Text2))
		ui.Link(i18n.T("Download the latest version from actnow.dev"), downloadURL).Style(s.FontSize(px(t, fsCaption)))
		return
	case akup.UpToDate:
		ui.Text(i18n.T("Auralink is up to date (%s)", uitext.OrDash(st.Current))).Style(s.TextColor(uiTok.Text2))
		return
	case akup.Failed:
		msg := i18n.T("The update did not install: %s. Auralink is unchanged.", updateErrText(st.Err))
		if st.Step == "check" {
			msg = i18n.T("Cannot check for updates: %s", updateErrText(st.Err))
		}
		kind, where := "update_install_failed", "Update panel"
		if st.Step == "check" {
			kind = "update_check_failed"
		}
		errMsg := ""
		if st.Err != nil {
			errMsg = st.Err.Error()
		}
		notice("upd-failed", noticeError, msg, "", func() {
			a.reportLink(failure{key: st.Step, title: i18n.T("The update failed"), code: codeUpdate, kind: kind, where: where, message: errMsg})
		}, nil)
		if st.Release == nil {
			return
		}
	}
	switch st.Phase {
	case akup.Downloading:
		ui.Column().Key("upd-progress").Style(s.Gap(px(t, sp1))).Children(func() {
			ui.ProgressBar(st.Fraction()).Key("upd-bar").Label(i18n.T("Downloading the update"))
			line := i18n.T("Downloading… %s", updatePercent(st.Fraction()))
			if st.Total > 0 {
				line += " · " + uitext.HumanBytes(st.Downloaded) + " / " + uitext.HumanBytes(st.Total)
			}
			caption(line)
		})
	case akup.Ready:
		ui.Text(i18n.T("The new version runs once Auralink restarts.")).Key("upd-ready").Style(s.TextColor(uiTok.Text2))
	}
	if st.Release == nil {
		return
	}
	if i18n.Locale() == "zh-Hans" && st.NotesLocale == "en" {
		caption(i18n.T("These notes are not translated yet; here they are in English.")).Key("upd-notes-en")
	}
	notes := st.Notes
	if strings.TrimSpace(notes) == "" {
		notes = i18n.T("No notes for this version.")
	}
	ui.Column().Key("upd-notes").Style(s.Margin(px(t, sp1), 0, 0, 0)).Children(func() {
		markdown.View(notes, &a.updMd).Key("upd-md")
	})
}

func (a *app) updatePanelFooter() {
	st := a.updSt
	ui.Spacer()
	switch st.Phase {
	case akup.Available:
		ghostButton(i18n.T("Later")).Key("upd-later").OnClick(func() {
			a.updPanel = false
			a.bump()
		})
		primaryButton(i18n.T("Download and Install")).Key("upd-install").OnClick(func() {
			a.installUpdate()
		})
	case akup.Downloading:
		ghostButton(i18n.T("Hide")).Key("upd-hide").OnClick(func() {
			a.updPanel = false
			a.bump()
		})
	case akup.Ready:
		ghostButton(i18n.T("Later")).Key("upd-later").OnClick(func() {
			a.updPanel = false
			a.bump()
		})
		primaryButton(i18n.T("Restart to Finish the Update")).Key("upd-restart").OnClick(func() {
			a.restartForUpdate()
		})
	case akup.Failed:
		ghostButton(i18n.T("Close")).Key("upd-close").OnClick(func() {
			a.updPanel = false
			a.upd.Dismiss()
			a.bump()
		})
		primaryButton(i18n.T("Try again")).Key("upd-retry").OnClick(func() {
			a.upd.Dismiss()
			a.checkForUpdates()
		})
	default:
		ui.Button(i18n.T("OK")).Key("upd-ok").OnClick(func() {
			a.updPanel = false
			a.upd.Dismiss()
			a.bump()
		})
	}
}

// updateSettingsSection is the Updates part of Settings → About: check
// now, check automatically, beta updates, install without asking, the
// changelog.
func (a *app) updateSettingsSection() {
	ui.Dynamic(func() {
		a.rev.Get()
		if a.upd == nil {
			return
		}
		st := a.updSt
		sectionTitle(i18n.T("Updates"))
		if a.bundleUpdated || st.Phase == akup.Ready {
			settingRowNote("about-relaunch", i18n.T("Update installed"), i18n.T("The new version runs once Auralink restarts."), func() {
				primaryButton(i18n.T("Restart Auralink")).Key("about-relaunch-btn").OnClick(func() {
					a.restartForUpdate()
				})
			})
		}
		last := a.prefs.Updates.LastCheck
		if st.CheckedAt.After(last) {
			last = st.CheckedAt
		}
		desc := ""
		switch {
		case !a.updEnabled():
			desc = i18n.T("This copy cannot update itself: it is a development build, or it is in a folder Auralink cannot write to. Move Auralink to Applications.")
		case st.Phase == akup.Checking:
			desc = i18n.T("Checking for updates…")
		case st.Phase == akup.Available && st.Release != nil:
			desc = i18n.T("Auralink %s is available", st.Release.Version)
		case last.IsZero():
			desc = i18n.T("New versions come from actnow.dev, with their notes. Not checked yet.")
		default:
			desc = i18n.T("New versions come from actnow.dev, with their notes. Last checked %s.", uitext.TimeAgo(last))
		}
		settingRowNote("about-update", i18n.T("Check for updates"), desc, func() {
			ui.Button(i18n.T("Check for Updates…")).Key("about-update").Disabled(st.Phase == akup.Checking).OnClick(func() {
				a.checkForUpdates()
			})
		})
		if a.updEnabled() {
			auto := ui.NewSignal(a.prefs.Updates.AutoCheckOn())
			settingRow("about-update-auto", i18n.T("Check automatically"), i18n.T("Once a day, in the background. A new version shows at the foot of the sidebar with its notes; it installs when you say so."), func() {
				ui.Switch(auto, "").Key("about-update-auto-switch").Label(i18n.T("Check for updates automatically")).OnChange(func() {
					a.setAutoCheck(auto.Peek())
				})
			})
			betaOn := a.betaOn()
			beta := ui.NewSignal(betaOn)
			note := i18n.T("Releases only. Turning it on offers betas too: new features sooner, and more bugs.")
			switch {
			case betaOn:
				note = i18n.T("Betas and releases, whichever is newer. Betas bring new features sooner, and more bugs.")
			case strings.Contains(a.version, "-"):
				note = i18n.T("Releases only. This beta stays until a release newer than it comes out: Auralink never goes back to an older version.")
			}
			settingRowNote("about-update-beta", i18n.T("Beta updates"), note, func() {
				ui.Switch(beta, "").Key("about-update-beta-switch").Label(i18n.T("Get beta versions")).OnChange(func() {
					a.setBeta(beta.Peek())
				})
			})
			install := ui.NewSignal(a.prefs.Updates.AutoInstall)
			settingRow("about-update-install", i18n.T("Install updates automatically"), i18n.T("Updates found in the background download and install without asking; Auralink then asks to restart. Off by default."), func() {
				ui.Switch(install, "").Key("about-update-install-switch").Label(i18n.T("Install updates without asking")).Disabled(!auto.Peek()).OnChange(func() {
					a.setAutoInstall(install.Peek())
				})
			})
		}
		settingRow("about-changelog-history", i18n.T("Changelog"), i18n.T("What changed in each version, in Auralink's language."), func() {
			ui.Button(i18n.T("Show Changelog…")).Key("about-changelog-history").OnClick(func() {
				a.openHistory()
			})
		})
	})
}

// historyDialog is the changelog: every version, newest first, its notes
// in Auralink's language (English where one has no translation).
func (a *app) historyDialog() {
	c := ui.Current()
	t := c.Theme()
	ui.Dynamic(func() {
		a.rev.Get()
		if !a.clogOpen {
			return
		}
		open := ui.NewSignal(true)
		ui.Watch(func() bool { return open.Get() }, func(on, _ bool) {
			if !on && a.clogOpen {
				a.clogOpen = false
				a.bump()
			}
		})
		dialogFrame("upd-history", open, i18n.T("Changelog"), i18n.T("Auralink · %s", i18n.Name(i18n.Locale())), px(t, 620), func() {
			switch {
			case a.clogLoading && a.clog == nil:
				ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("Loading…")).Style(s.TextColor(uiTok.Text2))
				})
				return
			case a.clogErr != "" && a.clog == nil:
				notice("hist-err", noticeError, i18n.T("The changelog could not be read: %s", a.clogErr), "", nil, nil)
				ui.Link(i18n.T("Read it on actnow.dev"), changelogURL).Style(s.FontSize(px(t, fsCaption)))
				return
			case a.clog == nil || len(a.clog.Entries) == 0:
				ui.Text(i18n.T("No versions published yet.")).Style(s.TextColor(uiTok.Text2))
				return
			}
			for i, e := range a.clog.Entries {
				if i > 0 {
					ui.Box().Style(s.Height(1), s.Background(uiTok.Line), s.Margin(px(t, sp3), 0))
				}
				ui.Column().Key("hist-" + e.Version).Style(s.Gap(px(t, sp2))).Children(func() {
					ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center), s.Wrap(true)).Children(func() {
						ui.Text(e.Version).Style(s.FontSize(px(t, fsSection)), s.FontWeight(600))
						if e.Date != "" {
							caption(e.Date)
						}
						if e.Channel == "beta" {
							tagChip(i18n.T("Beta"))
						}
						if e.Version == a.version {
							tagChip(i18n.T("This version"))
						}
					})
					if i18n.Locale() == "zh-Hans" && e.Locale == "en" {
						caption(i18n.T("These notes are not translated yet; here they are in English."))
					}
					markdown.View(e.Notes, &a.updMd).Key("hist-md-" + e.Version)
				})
			}
		}, func() {
			ui.Link(i18n.T("On actnow.dev"), changelogURL).Style(s.FontSize(px(t, fsCaption)))
			ui.Spacer()
			ui.Button(i18n.T("Close")).Key("hist-close").OnClick(func() {
				a.clogOpen = false
				a.bump()
			})
		})
	})
}
