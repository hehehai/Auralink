package main

// Settings → Privacy: what leaves this Mac (only what the user's
// providers need), and what Auralink keeps here: the history, its
// recordings, the text in the logs (plan §6). Where the recordings go and
// how long the history keeps entries are in the History settings dialog
// (history_settings.go), which a row opens.

import (
	"context"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/settings"
)

func (a *app) privacySettings() {

	t := viewTheme()
	sectionTitle(i18n.T("What leaves this Mac"))
	ui.Column().Key("priv-list").Style(style.Gap(px(t, sp1))).Children(func() {
		for _, s := range []string{
			i18n.T("Your recordings and the text to clean up, translate or rewrite go to the speech and language services you set up, and nowhere else. Auralink has no server of its own."),
			i18n.T("API keys stay in this Mac's Keychain."),
			i18n.T("The address of the browser tab in front is read only to pick your scene rules. It is never sent to a model; only the app's name is."),
			i18n.T("Auralink collects no usage data, crash reports or identifiers."),
		} {
			ui.Text("• "+s).Style(style.FontSize(px(t, fsCaption)), style.TextColor(style.Palette.TextMuted))
		}
	})

	sectionTitle(i18n.T("Kept on this Mac"))
	settingRow("priv-history", i18n.T("Keep a history"), i18n.T("Each transcription, translation and rewrite is saved with its source text, so you can find, copy or redo it."), func() {
		ui.Switch(a.settingsForm.keepHistory, "").Key("priv-history").Label(i18n.T("Save each result")).OnChange(func() {
			on := a.settingsForm.keepHistory.Peek()
			a.updateSettings(func(s *settings.Settings) {
				s.Privacy.KeepHistory = on
				if !on {
					s.Privacy.KeepAudio = false
				}
			})
		})
	})
	settingRow("priv-audio", i18n.T("Keep the recordings"), i18n.T("Saves the audio with each history entry, to listen again or recognise it once more. When this is off, a recording whose recognition failed is still kept for 7 days, so that you can retry it."), func() {
		ui.Switch(a.settingsForm.keepAudio, "").Key("priv-audio").Label(i18n.T("Save each recording")).Disabled(func() bool {
			return !a.settingsForm.keepHistory.Get()
		}).OnChange(func() {
			on := a.settingsForm.keepAudio.Peek()
			a.updateSettings(func(s *settings.Settings) { s.Privacy.KeepAudio = on })
		})
	})
	settingRow("priv-hist-settings", i18n.T("History settings"), i18n.T("Where the recordings are kept, exporting them, and the automatic clean-up of old entries."), func() {
		ui.Button(i18n.T("Open…")).Key("priv-hist-settings").OnClick(func() {
			a.showHistorySettings()
		})
	})
	settingRow("priv-clear", i18n.T("Clear the history"), i18n.T("Deletes every entry and its recording. Your dictionary and settings stay."), func() {
		ui.Button(i18n.T("Clear…")).Key("priv-clear").OnClick(func() {
			a.clearHistoryAsk.Set(true)
		})
	})

	sectionTitle(i18n.T("Logs"))
	settingRow("priv-log-text", i18n.T("Write text to the log"), i18n.T("Off, the log records only lengths and timings of what you said and got back, never the text. Turn it on to report a problem, then off again."), func() {
		ui.Switch(a.settingsForm.logText, "").Key("priv-log-text").Label(i18n.T("Log what was said")).OnChange(func() {
			on := a.settingsForm.logText.Peek()
			a.updateSettings(func(s *settings.Settings) { s.Privacy.LogText = on })
		})
	})
	a.clearHistoryDialog()
}

// clearHistoryDialog confirms Clear the history.
func (a *app) clearHistoryDialog() {

	t := viewTheme()
	ui.Dialog(a.clearHistoryAsk, func(panel ui.Element) {
		panel.Key("priv-clear-ask")
		ui.Text(i18n.T("Clear the history?")).Style(style.FontWeight(style.Bold))
		ui.Text(i18n.T("Every transcription, translation and rewrite, and their recordings, are deleted. This cannot be undone.")).Style(style.Width(px(t, 380)))
		ui.Row().Style(style.Gap(px(t, sp2)), style.Justify(style.End)).Children(func() {
			ui.Button(i18n.T("Cancel")).Key("priv-clear-cancel").AutoFocus().OnClick(func() {
				a.clearHistoryAsk.Set(false)
			})
			recordButton(i18n.T("Delete the history")).Key("priv-clear-confirm").OnClick(func() {
				a.clearHistoryAsk.Set(false)
				a.clearHistory()
			})
		})
	})
}

// clearHistory deletes every history entry, in the background.
func (a *app) clearHistory() {
	h := a.lib.store.History()
	a.async(func() {
		n, err := h.DeleteAll(context.Background(), "")
		a.post(func() {
			if err != nil {
				a.toast(i18n.T("Could not clear the history: %v", err))
				return
			}
			a.toast(i18n.N(n, "Deleted %d entry", "Deleted %d entries", n))
			a.historyChanged() // history_page.go
		})
	})
}
