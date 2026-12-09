package main

// Settings → Storage (AudioSmith's, for Auralink's files): what takes
// room, opening the folders, moving the data folder (internal/datadir) and
// the reset tiers: the look, all settings, everything.

import (
	"context"

	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/datadir"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/recordings"
	"github.com/hehehai/Auralink/internal/secrets"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/store/sqlitestore"
	"github.com/hehehai/Auralink/internal/uitext"
	asettings "github.com/hehehai/actnowkit/settings"
)

// storageState is the Storage page's state.
type storageState struct {
	dataHome string // the default data folder (location.json lives there); "" = the one in use
	logDir   string

	stReport  *storageReport
	stLoading bool
	stLoc     datadir.Location

	moving     bool
	moveDone   int64
	moveTotal  int64
	moveTo     string
	moveErr    string
	moveCancel context.CancelFunc

	resetAsk  string // "settings" | "everything": the confirmation shown
	resetText *ui.Signal[string]
	resetKeys *ui.Signal[bool]
}

func (a *app) ensureStorageSigs() {
	if a.resetText == nil {
		a.resetText = ui.NewSignal("")
	}
	if a.resetKeys == nil {
		a.resetKeys = ui.NewSignal(false)
	}
}

// storageReport is what takes room.
type storageReport struct {
	cats []storageCat
	data int64 // the data folder, all of it
	free int64 // free space on the data folder's disk
}

// storageCat is a category of files.
type storageCat struct {
	id, title string
	bytes     int64
	dir       string // to open; "" = none
}

// Test seams: relaunching the app, choosing a folder.
var (
	appRelaunch   = func() { mygo.App.Relaunch() }
	chooseMoveDir = func(a *app, then func(string)) {
		go func() {
			dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: i18n.T("Move the data folder to…"),
				Directory: true, CreateDirectories: true, ButtonLabel: i18n.T("Move here")})
			if err != nil || len(dirs) == 0 {
				return
			}
			a.post(func() { then(dirs[0]) })
		}()
	}
)

func (a *app) dataDir() string { return a.lib.store.Dir() }

// home is the default data folder.
func (a *app) home() string {
	if a.dataHome != "" {
		return a.dataHome
	}
	return a.dataDir()
}

// diskFree is the space free for the user on path's disk (a variable:
// snapshots pin it, snapshot_env_test.go).
var diskFree = func(path string) int64 {
	var st syscall.Statfs_t
	for p := path; p != "" && p != "/" && p != "."; p = filepath.Dir(p) {
		if syscall.Statfs(p, &st) == nil {
			return int64(st.Bavail) * int64(st.Bsize)
		}
	}
	if syscall.Statfs("/", &st) == nil {
		return int64(st.Bavail) * int64(st.Bsize)
	}
	return 0
}

// loadStorage measures the folders in the background.
func (a *app) loadStorage() {
	if a.stLoading {
		return
	}
	a.stLoading = true
	hist := a.lib.store.History()
	data, logs, audio := a.dataDir(), a.logDir, hist.AudioDir()
	a.stLoc = datadir.ReadLocation(a.home())
	a.async(func() {
		ctx := context.Background()
		r := &storageReport{}
		rec, _ := datadir.TreeSize(ctx, audio, nil)
		if audio != hist.DefaultAudioDir() {
			// A folder the user chose may hold other files: only the
			// recordings count (internal/recordings).
			_, rec, _ = recordings.Usage(ctx, hist)
		}
		r.cats = append(r.cats, storageCat{id: "audio", title: i18n.T("Recordings kept with the history"), bytes: rec, dir: audio})
		var db int64
		if ents, err := os.ReadDir(data); err == nil {
			for _, e := range ents {
				if strings.HasPrefix(e.Name(), sqlitestore.FileName) {
					if fi, err := e.Info(); err == nil {
						db += fi.Size()
					}
				}
			}
		}
		r.cats = append(r.cats, storageCat{id: "database", title: i18n.T("Library database"), bytes: db})
		r.data, _ = datadir.TreeSize(ctx, data, nil)
		inData := rec // the recordings, when they are in the data folder
		if rel, err := filepath.Rel(data, audio); err != nil || strings.HasPrefix(rel, "..") {
			inData = 0
		}
		r.cats = append(r.cats, storageCat{id: "other", title: i18n.T("Other"), bytes: max(r.data-inData-db, 0), dir: data})
		if logs != "" {
			lb, _ := datadir.TreeSize(ctx, logs, nil)
			r.cats = append(r.cats, storageCat{id: "logs", title: i18n.T("Logs"), bytes: lb, dir: logs})
		}
		r.free = diskFree(data)
		a.post(func() { a.stReport, a.stLoading = r, false })
	})
}

// startMove copies the data folder to dir/Auralink (or dir, when it is
// called Auralink or empty), then restarts to finish (internal/datadir).
func (a *app) startMove(dir string) {
	from := a.dataDir()
	to := dir
	if filepath.Base(dir) != "Auralink" {
		if ents, err := os.ReadDir(dir); err != nil || len(ents) > 0 {
			to = filepath.Join(dir, "Auralink")
		}
	}
	if filepath.Clean(to) == filepath.Clean(a.home()) && from != a.home() {
		// Back to the default folder: it keeps location.json.
	} else if err := datadir.CheckMoveTarget(from, to); err != nil {
		a.toast(i18n.T("Cannot move there: %v", err))
		return
	}
	need, _ := datadir.TreeSize(context.Background(), from, nil)
	if free := diskFree(filepath.Dir(to)); free > 0 && free < need+need/20+(256<<20) {
		a.toast(i18n.T("Not enough space there: %s needed, %s free.", uitext.HumanBytes(need), uitext.HumanBytes(free)))
		return
	}
	_, existed := os.Stat(to)
	ctx, cancel := context.WithCancel(context.Background())
	a.moving, a.moveTo, a.moveErr, a.moveDone, a.moveTotal, a.moveCancel = true, to, "", 0, need, cancel
	home := a.home()
	a.async(func() {
		skip := func(rel string) bool { return datadir.SkipData(rel, true) }
		err := datadir.CopyTree(ctx, from, to, skip, func(done, total int64) {
			a.post(func() { a.moveDone, a.moveTotal = done, total })
		})
		if err == nil {
			err = datadir.WriteJSON(filepath.Join(home, datadir.MoveFile), datadir.PendingMove{From: from, To: to})
		}
		a.post(func() {
			a.moveCancel = nil
			if err != nil {
				a.moving = false
				if existed != nil && to != home { // created by the move: roll back
					os.RemoveAll(to)
				} else {
					datadir.RemoveExcept(to)
				}
				if ctx.Err() == nil {
					a.moveErr = i18n.T("The data was not moved: %v", err)
				}
				return
			}
			appRelaunch() // the start finishes the move (datadir.Resolve)
		})
	})
}

// removePrevious deletes the folder the data was moved from.
func (a *app) removePrevious() {
	home, loc := a.home(), a.stLoc
	if loc.Previous == "" {
		return
	}
	a.async(func() {
		var err error
		if filepath.Clean(loc.Previous) == filepath.Clean(home) {
			err = datadir.RemoveExcept(home)
		} else {
			err = os.RemoveAll(loc.Previous)
		}
		loc.Previous = ""
		if err == nil {
			err = datadir.WriteJSON(filepath.Join(home, datadir.LocationFile), loc)
		}
		a.post(func() {
			if err != nil {
				a.toast(i18n.T("Could not remove it: %v", err))
			}
			a.stLoc = loc
			a.stReport = nil
		})
	})
}

// dismissMoveFailure forgets the last failed move.
func (a *app) dismissMoveFailure() {
	loc := a.stLoc
	loc.Failed = ""
	a.stLoc = loc
	home := a.home()
	a.async(func() { datadir.WriteJSON(filepath.Join(home, datadir.LocationFile), loc) })
}

// resetLook restores the appearance and the language.
func (a *app) resetLook() {
	d := settings.Defaults()
	a.updateSettings(func(s *settings.Settings) { s.Appearance = d.Appearance })
	a.setShared(asettings.KeyLanguage, d.General.Language) // family_settings.go: maybe the family's too
	a.sideW, a.navOpen = nil, nil
	a.toast(i18n.T("The look is back to its defaults"))
	a.bump()
}

// resetSettings restores every setting (the setup stays done; keys stay
// in the Keychain). The shared settings follow the ActNow family again,
// and take its values; what Auralink noted of the family (its shortcuts'
// times, the conflicts it announced) stays.
func (a *app) resetSettings() {
	a.updateSettings(func(s *settings.Settings) {
		fam := s.Family
		*s = settings.Defaults()
		s.Setup.Done = true
		s.Family = settings.Family{Migrated: fam.Migrated, KeysSince: fam.KeysSince, Prompted: fam.Prompted}
	})
	a.adoptShared() // family_settings.go
	a.sideW, a.navOpen = nil, nil
	a.toast(i18n.T("Every setting is back to its default"))
	a.bump()
}

// keychainItems are the Keychain items Auralink may have saved: a key
// per configured provider. (The ActNow family's keys the services use
// are eraseAll's: family_keys.go.)
func (a *app) keychainItems() []secrets.Item {
	var items []secrets.Item
	for _, p := range a.prefs.Providers.ASR {
		items = append(items, secrets.ASR(p.ID, ""))
	}
	for _, p := range a.prefs.Providers.LLM {
		items = append(items, secrets.LLM(p.ID, ""))
	}
	return items
}

// eraseAll removes the Keychain items (when asked) now, then restarts: the
// start erases the data and the logs (internal/datadir).
func (a *app) eraseAll() {
	a.ensureStorageSigs()
	keys, home, logs := a.resetKeys.Peek(), a.home(), a.logDir
	items := a.keychainItems()
	cs, shared := a.famCreds.Load(), a.sharedVendors()
	a.resetAsk = ""
	a.bump()
	h := a.lib.store.History()
	a.async(func() {
		if h.AudioDir() != h.DefaultAudioDir() {
			// Recordings outside the data folder (history_settings.go): the
			// start's erase does not reach them.
			if _, err := h.DeleteAudio(context.Background()); err != nil {
				log.Printf("erase: recordings: %v", err)
			}
		}
		if keys {
			for _, it := range items {
				it.Delete()
			}
			if cs != nil {
				eraseSharedKeys(cs, shared) // only Auralink's: other apps keep theirs
			}
		}
		err := datadir.WriteJSON(filepath.Join(home, datadir.ResetFile), datadir.PendingReset{Everything: true, Also: []string{logs}})
		a.post(func() {
			if err != nil {
				a.toast(i18n.T("Could not erase: %v", err))
				return
			}
			appRelaunch()
		})
	})
}

// storageSettings is Settings → Storage.
func (a *app) storageSettings() {

	t := viewTheme()
	a.ensureStorageSigs()
	if a.stReport == nil && !a.stLoading {
		a.loadStorage()
	}
	muted := func(s string) {
		ui.Text(s).Style(style.FontSize(px(t, fsCaption)), style.TextColor(style.Palette.TextMuted))
	}
	open := func(key, dir string) {
		if dir != "" && a.win != nil {
			d := dir
			ui.Button(i18n.T("Open")).Key(key).OnClick(func() {
				mygo.Shell.OpenPath(d)
			})
		}
	}

	sectionTitle(i18n.T("Data folder"))
	settingRow("st-data", uitext.ShortPath(a.dataDir()), i18n.T("Your history, its recordings, your dictionary and the database."), func() {
		open("st-open-data", a.dataDir())
		ui.Button(i18n.T("Move…")).Key("st-move").Disabled(func() bool { a.rev.Get(); return a.moving }).OnClick(func() {
			chooseMoveDir(a, a.startMove)
		})
	})
	ui.Dynamic(func() {
		a.rev.Get()
		if dir := a.prefs.History.AudioDir; dir != "" {
			// Recordings kept elsewhere (history_settings.go): the data
			// folder's move leaves them where they are.
			settingRowNote("st-audio", i18n.T("Recordings folder"), uitext.ShortPath(dir), func() {
				ui.Button(i18n.T("History settings…")).Key("st-audio-settings").OnClick(func() {
					a.showHistorySettings()
				})
			})
		}
		if l := a.stLoc; l.Previous != "" {
			settingRowNote("st-prev", i18n.T("The previous data folder is still there"), uitext.ShortPath(l.Previous), func() {
				ui.Button(i18n.T("Remove it")).Key("st-prev-rm").OnClick(func() {
					a.removePrevious()
				})
			})
		}
		if l := a.stLoc; l.Failed != "" {
			settingRowNote("st-failed", i18n.T("The last move did not happen"), l.Failed, func() {
				ui.Button(i18n.T("Dismiss")).Key("st-failed-ok").OnClick(func() {
					a.dismissMoveFailure()
				})
			})
		}
		if a.moveErr != "" {
			ui.Text(a.moveErr).Style(style.FontSize(px(t, fsCaption)), style.TextColor(style.Palette.Danger))
		}
	})

	sectionTitle(i18n.T("What takes room"))
	ui.Dynamic(func() {
		a.rev.Get()
		r := a.stReport
		if r == nil {
			ui.Row().Style(style.Gap(px(t, sp2))).Children(func() {
				ui.Spinner()
				muted(i18n.T("Measuring…"))
			})
			return
		}
		muted(i18n.T("Data folder: %s · free on its disk: %s", uitext.HumanBytes(r.data), uitext.HumanBytes(r.free)))
		ui.Box().Key("st-cats").Style(style.Columns(style.Tracks(style.Fr(1), style.Fixed(px(t, 90)), style.Fixed(px(t, 80)))), style.GapX(px(t, sp3)), style.GapY(px(t, 6)), style.Align(style.Center)).Children(func() {
			for _, cat := range r.cats {
				ui.Text(cat.title)
				ui.Text(uitext.HumanBytes(cat.bytes)).Style(style.TextColor(style.Palette.TextMuted), style.TextAlign(style.End))
				ui.Row().Key("cat-" + cat.id).Children(func() { open("open", cat.dir) })
			}
		})
	})

	sectionTitle(i18n.T("Reset"))
	settingRow("st-reset-look", i18n.T("Reset the look"), i18n.T("Theme, size, sidebar and language."), func() {
		ui.Button(i18n.T("Reset")).Key("st-reset-look").OnClick(func() {
			a.resetLook()
		})
	})
	settingRow("st-reset-settings", i18n.T("Reset all settings"), i18n.T("Every setting goes back to its default. Your history, dictionary and saved keys stay."), func() {
		ui.Button(i18n.T("Reset…")).Key("st-reset-settings").OnClick(func() {
			a.resetAsk = "settings"
			a.bump()
		})
	})
	settingRow("st-erase", i18n.T("Erase everything"), i18n.T("Deletes your history, recordings, dictionary, app enhancement rules, settings and logs, then restarts Auralink as new."), func() {
		ui.Button(i18n.T("Erase…")).Key("st-erase").OnClick(func() {
			a.resetAsk = "everything"
			a.resetText.Set("")
			a.bump()
		})
	})
	a.storageDialogs()
}

// storageDialogs are the confirmations and the move's progress.
func (a *app) storageDialogs() {

	t := viewTheme()
	a.ensureStorageSigs()

	askSettings := ui.NewSignal(a.resetAsk == "settings")
	askErase := ui.NewSignal(a.resetAsk == "everything")
	movingSig := ui.NewSignal(a.moving)

	ui.Watch(a.rev.Get, func(_, _ int) {
		askSettings.Set(a.resetAsk == "settings")
		askErase.Set(a.resetAsk == "everything")
		movingSig.Set(a.moving)
	})
	ui.Watch(func() bool { return askSettings.Get() }, func(on, _ bool) {
		if !on && a.resetAsk == "settings" {
			a.resetAsk = ""
		}
	})
	ui.Watch(func() bool { return askErase.Get() }, func(on, _ bool) {
		if !on && a.resetAsk == "everything" {
			a.resetAsk = ""
		}
	})

	ui.Dialog(askSettings, func(panel ui.Element) {
		panel.Key("st-ask-settings")
		ui.Text(i18n.T("Reset all settings?")).Style(style.FontWeight(style.Bold))
		ui.Text(i18n.T("Every setting goes back to its default. Your history, dictionary and saved keys stay.")).Style(style.Width(px(t, 380)))
		ui.Row().Style(style.Gap(px(t, sp2)), style.Justify(style.End)).Children(func() {
			ui.Button(i18n.T("Cancel")).Key("st-ask-cancel").AutoFocus().OnClick(func() {
				a.resetAsk = ""
				askSettings.Set(false)
			})
			ui.Button(i18n.T("Reset the settings")).Key("st-ask-ok").OnClick(func() {
				a.resetAsk = ""
				askSettings.Set(false)
				a.resetSettings()
			})
		})
	})

	ui.Dialog(askErase, func(panel ui.Element) {
		panel.Key("st-ask-erase")
		ui.Text(i18n.T("Erase everything?")).Style(style.FontWeight(style.Bold))
		ui.Text(i18n.T("This deletes your history and its recordings, your dictionary, your app enhancement rules, every setting and the logs. It cannot be undone. Auralink restarts as on its first day.")).Style(style.Width(px(t, 420)))
		ui.Checkbox(a.resetKeys, i18n.T("Also delete the API keys saved in the Keychain")).Key("st-erase-keys")
		ui.Text(i18n.T("Type DELETE to confirm.")).Style(style.FontSize(px(t, fsCaption)), style.TextColor(style.Palette.TextMuted))
		ui.TextInput(a.resetText).Placeholder("DELETE").Key("st-erase-text").Style(style.Width(px(t, 200))).Label(i18n.T("Type DELETE to confirm."))
		ui.Row().Style(style.Gap(px(t, sp2)), style.Justify(style.End)).Children(func() {
			ui.Button(i18n.T("Cancel")).Key("st-erase-cancel").AutoFocus().OnClick(func() {
				a.resetAsk = ""
				askErase.Set(false)
			})
			recordButton(i18n.T("Erase and restart")).Key("st-erase-ok").Disabled(func() bool {
				return strings.TrimSpace(a.resetText.Get()) != "DELETE"
			}).OnClick(func() {
				askErase.Set(false)
				a.eraseAll()
			})
		})
	})

	ui.DialogBase(movingSig, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(style.RGBA(0, 0, 0, 0.3)))
		panel.Key("st-moving").Style(
			style.Width(px(t, 440)),
			style.Radius(px(t, radiusCard)),
			style.Background(style.Palette.Background),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Padding(px(t, sp5)),
		).Label(i18n.T("Moving the data folder"))
		ui.Column().Style(style.Gap(px(t, 10))).Children(func() {
			ui.Text(i18n.T("Moving the data folder")).Style(style.FontWeight(style.Bold))
			ui.Text(func() string {
				a.rev.Get()
				return i18n.T("Copying to %s. Auralink restarts when the copy is checked, and finishes the move as it starts.", uitext.ShortPath(a.moveTo))
			}).Style(style.FontSize(px(t, fsCaption)))
			ui.ProgressBar(func() float64 {
				a.rev.Get()
				if a.moveTotal > 0 {
					return float64(a.moveDone) / float64(a.moveTotal)
				}
				return 0
			})
			ui.Text(func() string {
				a.rev.Get()
				return uitext.HumanBytes(a.moveDone) + " / " + uitext.HumanBytes(a.moveTotal)
			}).Style(style.FontSize(px(t, fsCaption)), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Justify(style.End)).Children(func() {
				ui.Button(i18n.T("Cancel")).Key("st-move-cancel").Disabled(func() bool {
					a.rev.Get()
					return a.moveCancel == nil
				}).OnClick(func() {
					if a.moveCancel != nil {
						a.moveCancel()
					}
				})
			})
		})
	})
}
