package main

// The History page's History settings dialog (Voxt's
// HistoryAudioSettingsSheet): the recordings (keeping them, as Settings →
// Privacy; their folder, moved with them; their size; exporting them;
// deleting them all) and the automatic clean-up (on, keeping 90 days and
// any number of entries by default, as Voxt). A clean-up setting that
// would delete entries now asks first, with their number. The work is in
// history_settings_ops.go (the recordings) and history_cleanup.go (the
// clean-up). Ported from VoxtNew (9fa88583, 359ca490).

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/uitext"
)

// histSettingsState is the dialog's state.
type histSettingsState struct {
	open    bool
	openSig *ui.Signal[bool]
	// The clean-up's controls, and the setting and language they show
	// (formFor; "" = read them again, "asking" = a choice waits for its
	// count or its question).
	cleanOn           bool
	daysSel, countSel string
	formFor           string
	exportSel         string
	// The question before a clean-up setting deletes entries: open, how
	// many, the setting.
	pruneAsk    bool
	pruneAskSig *ui.Signal[bool]
	pruneN      int
	pruneTo     settings.History
	// The question before deleting every recording.
	delAudioAsk    bool
	delAudioAskSig *ui.Signal[bool]
	// The recordings' number (-1: unknown) and size; usageFor is ""
	// (measure them), "loading" or "done"; usageSeq numbers the reads.
	usageN     int
	usageBytes int64
	usageFor   string
	usageSeq   int
	// audioMissing is the folder chosen for the recordings when it was
	// not there (the default one is in use meanwhile).
	audioMissing string
	// busy is the job running ("move", "export"), with its progress.
	busy        string
	done, total int
	cancel      context.CancelFunc
}

func (hs *histSettingsState) init() {
	if hs.openSig == nil {
		hs.openSig = ui.NewSignal(hs.open)
	}
	if hs.pruneAskSig == nil {
		hs.pruneAskSig = ui.NewSignal(hs.pruneAsk)
	}
	if hs.delAudioAskSig == nil {
		hs.delAudioAskSig = ui.NewSignal(hs.delAudioAsk)
	}
}

// keepDaysLabels and keepCountLabels are the choices' labels, in
// settings.KeepDaysChoices' and KeepCountChoices' order.
func keepDaysLabels() []string {
	return []string{i18n.T("1 year"), i18n.T("6 months"), i18n.T("3 months"), i18n.T("30 days"), i18n.T("1 week")}
}

func keepCountLabels() []string {
	out := []string{i18n.T("No limit")}
	for _, n := range settings.KeepCountChoices[1:] {
		out = append(out, strconv.Itoa(n))
	}
	return out
}

// histSearch is the History page's search.
func (a *app) histSearch() string { return strings.TrimSpace(a.hist.query) }

// historySettingsButton is the History page's button that opens the
// dialog, right of its search field.
func (a *app) historySettingsButton() {
	iconButton(icons.Tuning2, i18n.T("History settings")).Key("hist-settings-btn").Style(style.NoShrink(true)).OnClick(func() {
		a.openHistorySettingsDialog()
	})
}

// openHistorySettingsDialog opens the dialog, measuring the recordings
// and looking for a missing folder again.
func (a *app) openHistorySettingsDialog() {
	hs := &a.histSet
	hs.init()
	hs.open, hs.formFor, hs.usageFor = true, "", ""
	hs.openSig.Set(true)
	if hs.busy == "" {
		a.applyAudioDir()
	}
	a.bump()
}

// syncHistForm sets the clean-up's controls from the setting, unless a
// choice is on its way to it.
func (a *app) syncHistForm() {
	hs := &a.histSet
	h := a.prefs.History
	key := strconv.FormatBool(h.CleanupOff) + "/" + strconv.Itoa(h.Days()) + "/" + strconv.Itoa(h.Count()) + "/" + i18n.Locale()
	if hs.formFor == key || hs.formFor == "asking" {
		return
	}
	hs.formFor, hs.cleanOn = key, !h.CleanupOff
	hs.daysSel = keepDaysLabels()[max(slices.Index(settings.KeepDaysChoices, h.Days()), 0)]
	hs.countSel = keepCountLabels()[max(slices.Index(settings.KeepCountChoices, h.Count()), 0)]
}

// historySettingsDialog is the dialog, and its questions over it.
func (a *app) historySettingsDialog() {
	hs := &a.histSet
	hs.init()
	ui.Watch(hs.openSig.Get, func(open, _ bool) {
		hs.open = open
	})
	ui.Show(hs.openSig, func() {
		dialogFrame("hist-set", hs.openSig, i18n.T("History settings"), "", 560, func() {
			ui.Dynamic(func() {
				a.rev.Get()
				if hs.usageFor == "" {
					a.loadRecordingUsage()
				}
				a.syncHistForm()
				a.histRecordingsSection()
				a.histCleanupSection()
			})
		}, func() {
			ui.Spacer()
			primaryButton(i18n.T("Done")).Key("hist-set-done").OnClick(func() {
				hs.open = false
				hs.openSig.Set(false)
			})
		})
	})
	a.histSetQuestions()
}

// histRecordingsSection is the dialog's Recordings section.
func (a *app) histRecordingsSection() {
	c := ui.Current()
	t := c.Theme()
	hs := &a.histSet
	h := a.lib.store.History()
	busy := hs.busy != ""
	sectionTitleText(i18n.T("Recordings"))
	settingRow("hist-set-audio", i18n.T("Keep the recordings"), i18n.T("Saves the audio with each history entry, to listen again or recognise it once more. When this is off, a recording whose recognition failed is still kept for 7 days, so that you can retry it."), func() {
		ui.Switch(a.settingsForm.keepAudio, "").Key("hist-set-audio").Label(i18n.T("Save each recording")).Disabled(!a.prefs.Privacy.KeepHistory).OnChange(func() {
			on := a.settingsForm.keepAudio.Peek()
			a.updateSettings(func(s *settings.Settings) { s.Privacy.KeepAudio = on })
		})
	})
	chosen := a.prefs.History.AudioDir
	shown := chosen
	if shown == "" {
		shown = h.DefaultAudioDir()
	}
	move := i18n.T("Choosing another folder moves the recordings there: each one is copied and checked before the original is deleted.")
	settingRowNoteTip("hist-set-dir", i18n.T("Storage location"), move, uitext.ShortPath(shown), func() {
		ui.Button(i18n.T("Choose…")).Key("hist-set-choose").Disabled(busy).OnClick(func() {
			chooseFolder(a, i18n.T("Move the recordings to…"), i18n.T("Move here"), a.moveRecordings)
		})
		iconButton(icons.FolderOpen, i18n.T("Show in Finder")).Key("hist-set-finder").OnClick(func() {
			revealInFinder(h.AudioDir())
		})
		if chosen != "" {
			ui.Button(i18n.T("Use the default")).Key("hist-set-default").Disabled(busy).OnClick(func() {
				a.moveRecordings("")
			})
		}
	})
	if m := hs.audioMissing; m != "" {
		notice("hist-set-missing", noticeWarn, i18n.T("%s is not available: new recordings go to %s until it is back.", uitext.ShortPath(m), uitext.ShortPath(h.DefaultAudioDir())), "", nil, nil)
	}
	usage := i18n.T("Measuring…")
	switch {
	case hs.usageFor != "done":
	case hs.usageN < 0:
		usage = i18n.T("Could not measure them")
	default:
		usage = i18n.N(hs.usageN, "%d recording · %s", "%d recordings · %s", hs.usageN, uitext.HumanBytes(hs.usageBytes))
	}
	settingRowNote("hist-set-usage", i18n.T("Saved recordings"), usage, func() {
		ui.Button(i18n.T("Delete all…")).Key("hist-set-delete").Disabled(busy || hs.usageN <= 0).OnClick(func() {
			hs.delAudioAsk = true
			hs.delAudioAskSig.Set(true)
		})
	})
	settingRow("hist-set-export", i18n.T("Export recordings"), i18n.T("Copies the recordings into a folder you choose: a folder for each feature, each file named by its date and first words."), func() {
		opts := []string{i18n.T("All recordings"), a.shownLabel()}
		if !slices.Contains(opts, hs.exportSel) {
			hs.exportSel = opts[0]
		}
		exportSig := ui.NewSignal(hs.exportSel)
		ui.Select(exportSig, opts).Key("hist-set-scope").Label(i18n.T("Which recordings")).Style(style.Width(px(t, 200)), style.Shrink(1), style.MinWidth(px(t, 120))).OnChange(func() {
			hs.exportSel = exportSig.Peek()
		})
		ui.Button(i18n.T("Export…")).Key("hist-set-export").Disabled(busy || hs.usageN == 0).OnClick(func() {
			only := hs.exportSel == opts[1]
			chooseFolder(a, i18n.T("Export the recordings to…"), i18n.T("Export here"), func(dir string) { a.exportRecordings(dir, only) })
		})
	})
	if busy {
		a.histWorkRow()
	}
}

// shownLabel names the recordings the History page shows: its tab, and
// its search.
func (a *app) shownLabel() string {
	tab := []string{i18n.T("Transcribe"), i18n.T("Translate"), i18n.T("Rewrite")}[min(max(a.hist.tab, 0), 2)]
	q := a.histSearch()
	if q == "" {
		return i18n.T("%s only", tab)
	}
	if r := []rune(q); len(r) > 16 {
		q = string(r[:16]) + "…"
	}
	return i18n.T("%s matching “%s”", tab, q)
}

// histWorkRow is the job's progress and its Cancel.
func (a *app) histWorkRow() {
	c := ui.Current()
	t := c.Theme()
	hs := &a.histSet
	ui.Row().Key("hist-set-busy").Style(style.Gap(px(t, sp3)), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(px(t, 6))).Children(func() {
			label := i18n.T("Exporting the recordings… %d of %d", hs.done, hs.total)
			if hs.busy == "move" {
				label = i18n.T("Moving the recordings… %d of %d", hs.done, hs.total)
			}
			caption(label)
			frac := 0.0
			if hs.total > 0 {
				frac = float64(hs.done) / float64(hs.total)
			}
			ui.ProgressBar(frac)
		})
		ui.Button(i18n.T("Cancel")).Key("hist-set-cancel").Disabled(hs.cancel == nil).OnClick(func() {
			if hs.cancel != nil {
				hs.cancel()
			}
		})
	})
}

// histCleanupSection is the dialog's Auto-cleanup section.
func (a *app) histCleanupSection() {
	c := ui.Current()
	t := c.Theme()
	hs := &a.histSet
	sectionTitleText(i18n.T("Auto-cleanup")).Style(style.Margin(px(t, sp4), 0, 0, 0))
	ask := func(next settings.History) {
		hs.formFor = "asking"
		a.askCleanup(next)
	}
	settingRow("hist-set-clean", i18n.T("Clean up automatically"), i18n.T("Deletes old entries with their recordings: when Auralink starts, after each new entry, and when you change these settings."), func() {
		cleanSig := ui.NewSignal(hs.cleanOn)
		ui.Switch(cleanSig, "").Key("hist-set-clean").Label(i18n.T("Clean up the history")).OnChange(func() {
			on := cleanSig.Peek()
			hs.cleanOn = on
			next := a.prefs.History
			next.CleanupOff = !on
			if on {
				ask(next)
			} else {
				a.saveCleanup(next)
			}
		})
	})
	if !hs.cleanOn {
		caption(i18n.T("Entries stay until you delete them."))
		return
	}
	settingRow("hist-set-days", i18n.T("Keep entries for"), "", func() {
		opts := keepDaysLabels()
		daysSig := ui.NewSignal(hs.daysSel)
		ui.Select(daysSig, opts).Key("hist-set-days").Label(i18n.T("Keep entries for")).Style(style.Width(px(t, 160))).OnChange(func() {
			hs.daysSel = daysSig.Peek()
			next := a.prefs.History
			next.KeepDays = settings.KeepDaysChoices[max(slices.Index(opts, hs.daysSel), 0)]
			ask(next)
		})
	})
	settingRow("hist-set-count", i18n.T("Keep at most"), i18n.T("The newest entries of each feature: Transcribe, Translate and Rewrite each keep this many."), func() {
		opts := keepCountLabels()
		countSig := ui.NewSignal(hs.countSel)
		ui.Select(countSig, opts).Key("hist-set-count").Label(i18n.T("Keep at most")).Style(style.Width(px(t, 160))).OnChange(func() {
			hs.countSel = countSig.Peek()
			next := a.prefs.History
			next.KeepCount = settings.KeepCountChoices[max(slices.Index(opts, hs.countSel), 0)]
			ask(next)
		})
	})
}

// histSetQuestions are the dialog's confirmations: a clean-up that
// deletes entries now, deleting every recording.
func (a *app) histSetQuestions() {

	t := viewTheme()
	hs := &a.histSet
	hs.init()
	ui.Watch(hs.pruneAskSig.Get, func(open, _ bool) {
		hs.pruneAsk = open
		if !open && hs.formFor == "asking" {
			hs.formFor = "" // not saved: the controls show the setting again
			a.bump()
		}
	})
	ui.Watch(hs.delAudioAskSig.Get, func(open, _ bool) {
		hs.delAudioAsk = open
	})
	ui.Dialog(hs.pruneAskSig, func(panel ui.Element) {
		n := hs.pruneN
		panel.Key("hist-prune-ask").Children(func() {
			ui.Text(i18n.N(n, "Delete %d entry now?", "Delete %d entries now?", n)).Style(style.FontWeight(style.Bold))
			ui.Text(i18n.N(n, "This will delete %d entry and its recording now, and others as they pass the limit. This cannot be undone.",
				"This will delete %d entries and their recordings now, and others as they pass the limit. This cannot be undone.", n)).Style(style.Width(px(t, 380)))
			ui.Row().Style(style.Gap(px(t, sp2)), style.Justify(style.End)).Children(func() {
				ui.Button(i18n.T("Cancel")).Key("hist-prune-cancel").AutoFocus().OnClick(func() {
					hs.pruneAsk = false
					hs.pruneAskSig.Set(false)
				})
				recordButton(i18n.T("Delete")).Key("hist-prune-ok").OnClick(func() {
					hs.pruneAsk = false
					hs.formFor = ""
					hs.pruneAskSig.Set(false)
					a.saveCleanup(hs.pruneTo)
				})
			})
		})
	})
	ui.Dialog(hs.delAudioAskSig, func(panel ui.Element) {
		panel.Key("hist-delaudio-ask").Children(func() {
			ui.Text(i18n.T("Delete every recording?")).Style(style.FontWeight(style.Bold))
			ui.Text(i18n.T("The recordings of every entry are deleted; the entries and their texts stay. This cannot be undone.")).Style(style.Width(px(t, 380)))
			ui.Row().Style(style.Gap(px(t, sp2)), style.Justify(style.End)).Children(func() {
				ui.Button(i18n.T("Cancel")).Key("hist-delaudio-cancel").AutoFocus().OnClick(func() {
					hs.delAudioAsk = false
					hs.delAudioAskSig.Set(false)
				})
				recordButton(i18n.T("Delete the recordings")).Key("hist-delaudio-ok").OnClick(func() {
					hs.delAudioAsk = false
					hs.delAudioAskSig.Set(false)
					a.deleteRecordings()
				})
			})
		})
	})
}

// historyFolderNotice is the History page's notice of a recordings
// folder that is missing.
func (a *app) historyFolderNotice() {

	t := viewTheme()
	ui.Dynamic(func() {
		a.rev.Get()
		m := a.histSet.audioMissing
		if m == "" {
			return
		}
		ui.Column().Style(style.Padding(0, px(t, sp6), px(t, sp3)), style.NoShrink(true)).Children(func() {
			notice("hist-missing", noticeWarn, i18n.T("%s is not available: new recordings go to %s until it is back.", uitext.ShortPath(m), uitext.ShortPath(a.lib.store.History().DefaultAudioDir())), "", func() {
				ghostButton(i18n.T("History settings")).Key("hist-missing-open").OnClick(func() {
					a.openHistorySettingsDialog()
				})
			}, nil)
		})
	})
}

// showHistorySettings goes to the History page and opens the dialog
// (Settings → Privacy and Storage link to it).
func (a *app) showHistorySettings() {
	a.navigate("/history")
	a.openHistorySettingsDialog()
}
