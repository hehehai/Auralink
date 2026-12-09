package main

// The Dictionary page (/dictionary, plan §2.3, D4): the user's terms,
// kept by hand in 0.1. Each term has the spelling it must have, aliases
// (what speech recognition tends to hear instead), a note and a switch.
// Terms go to the speech service as hints (dict.Hints) and to the
// language model as a glossary (compose.Glossary); the switches at the
// top say where. Search, add, edit, delete, and import or export CSV and
// plain text (internal/dict).
//
// The page keeps the terms of its search in memory, read in the
// background when it shows and after each change; sessions read the
// store themselves, so a change applies to the next one.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/core"
	"github.com/hehehai/Auralink/internal/dict"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// dictionaryState is the Dictionary page's view state.
type dictionaryState struct {
	dv dictView
}

type dictView struct {
	query string
	// list holds the terms read for listFor (the search); "\x00" before
	// the first read. seq numbers the reads: only the last one lands.
	list    []store.Term
	listFor string
	read    bool
	seq     int
	loading bool
	err     string
	total   int // terms in the dictionary (the last read without a search)
	// The term dialog.
	editOpen bool
	edit     termEdit
	// importing: an import runs.
	importing bool
}

// termEdit is the term dialog's fields: a new term when id is "".
type termEdit struct {
	id              string
	term, aliases   string
	note            string
	enabled         bool
	err             string
	saving          bool
	createdAt       time.Time
	original, title string
}

// Test seams: the file dialogs of Import and Export.
var (
	chooseImportFile = func(a *app, then func(string)) {
		go func() {
			files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: i18n.T("Import terms"),
				Filters: []mygo.FileFilter{{Name: i18n.T("Dictionary (CSV or text)"), Extensions: []string{"csv", "txt"}}}})
			if err != nil || len(files) == 0 {
				return
			}
			a.post(func() { then(files[0]) })
		}()
	}
	chooseExportFile = func(a *app, name string, then func(string)) {
		go func() {
			dst, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: a.win, Title: i18n.T("Export terms"), DefaultPath: name,
				Filters: []mygo.FileFilter{{Name: strings.ToUpper(filepath.Ext(name)[1:]), Extensions: []string{filepath.Ext(name)[1:]}}}})
			if err != nil || dst == "" {
				return
			}
			a.post(func() { then(dst) })
		}()
	}
)

// dictShown runs when the router goes to the page (pageShown).
func (a *app) dictShown() { a.loadDict() }

// loadDict reads the terms of the search in the background.
func (a *app) loadDict() {
	d := &a.dv
	d.seq++
	d.loading = true
	seq, q := d.seq, strings.TrimSpace(d.query)
	repo := a.lib.store.Dictionary()
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		list, err := repo.List(ctx, q)
		a.post(func() {
			d := &a.dv
			if seq != d.seq {
				return
			}
			d.loading, d.read, d.listFor = false, true, q
			if err != nil {
				d.err = err.Error()
				return
			}
			d.list, d.err = list, ""
			if q == "" {
				d.total = len(list)
			}
		})
	})
}

func (a *app) dictionaryPage() {

	t := viewTheme()
	d := &a.dv
	if !d.read && !d.loading {
		a.loadDict()
	}
	dictOn := bindSignal(a.rev, &a.prefs.Dictionary.Enabled, func(v bool) {
		a.updateSettings(func(s *settings.Settings) { s.Dictionary.Enabled = v })
	})
	querySig := bindSignal(a.rev, &d.query)
	listMemo := ui.NewMemoFunc(func() []store.Term {
		a.rev.Get()
		return d.list
	}, nil)

	pageHeader(i18n.T("Dictionary"), func() {
		ui.Show(
			func() bool { a.rev.Get(); return d.total > 0 },
			func() {
				ui.Text(func() string {
					a.rev.Get()
					return i18n.N(d.total, "%d term", "%d terms", d.total)
				}).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2), style.SingleLine(true))
			},
		)
		ui.Text(func() string {
			if dictOn.Get() {
				return i18n.T("On")
			}
			return i18n.T("Off")
		}).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2), style.SingleLine(true))
		ui.Switch(dictOn, "").Key("dict-on").Label(i18n.T("Use the dictionary")).Tooltip(i18n.T("Use the dictionary"))
		moreMenu("", func(m *ui.Menu) {
			m.Item(i18n.T("Import…")).OnClick(func() {
				a.importTerms()
			})
			m.Item(i18n.T("Export as CSV…")).OnClick(func() {
				a.exportTerms(dict.CSV)
			})
			m.Item(i18n.T("Export as text…")).OnClick(func() {
				a.exportTerms(dict.Text)
			})
		}).Key("dict-more")
		primaryIconButton(icons.Add, i18n.T("Add term")).Key("dict-add").OnClick(func() {
			a.openTerm(store.Term{Enabled: true})
		})
	})
	ui.Column().Style(style.Padding(px(t, sp1), px(t, sp6), px(t, sp2), px(t, sp6)), style.Gap(px(t, sp2)), style.NoShrink(true)).Children(func() {
		ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.Wrap(true)).Children(func() {
			searchField("dict-search", querySig, i18n.T("Search terms"), px(t, 320)).Label(i18n.T("Search the dictionary")).OnChange(func() {
				d.query = querySig.Peek()
				a.loadDict()
			})
			a.dictSwitches(dictOn)
		})
		ui.Show(
			func() bool { return !dictOn.Get() },
			func() {
				notice("dict-off", noticeInfo, i18n.T("The dictionary is off: its terms go nowhere."), "", nil, nil)
			},
		)
		ui.Dynamic(func() {
			a.rev.Get()
			if d.err != "" {
				notice("dict-err", noticeError, i18n.T("Could not read the dictionary."), d.err, func() {
					ghostButton(i18n.T("Try again")).Key("dict-retry").OnClick(func() {
						a.loadDict()
					})
				}, nil)
			}
		})
	})
	ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Show(
			func() bool { a.rev.Get(); return d.read && len(d.list) > 0 },
			func() {
				ui.List(listMemo, func(tm store.Term) string { return tm.ID }, func(tm store.Term, _ ui.ListRow) {
					a.termRow(tm)
				}).Key("dict-list").Style(style.Grow(1), style.MinHeight(0), style.Gap(px(t, 2)), style.Padding(0, 0, px(t, sp4), 0))
			},
			func() {
				ui.Dynamic(func() {
					a.rev.Get()
					if d.read && len(d.list) == 0 {
						a.dictEmpty()
					}
				})
			},
		)
	})
	a.termDialog()
}

// dictSwitches say where the terms go.
func (a *app) dictSwitches(dictOn *ui.Signal[bool]) {

	t := viewTheme()
	off := func() bool { return !dictOn.Get() }
	hints := bindSignal(a.rev, &a.prefs.Dictionary.ASRHints, func(v bool) {
		a.updateSettings(func(s *settings.Settings) { s.Dictionary.ASRHints = v })
	})
	gl := bindSignal(a.rev, &a.prefs.Dictionary.Glossary, func(v bool) {
		a.updateSettings(func(s *settings.Settings) { s.Dictionary.Glossary = v })
	})
	ui.Row().Style(style.Gap(px(t, sp3)), style.Align(style.Center), style.Wrap(true)).Children(func() {
		ui.Checkbox(hints, i18n.T("Speech hints")).Key("dict-hints").Disabled(off).
			Tooltip(i18n.T("Sent to the speech service as words to expect (OpenAI-compatible: in the prompt; Doubao: hot words; Model Studio: context or vocabulary). Services keep a limited number: the terms changed last go first."))
		ui.Checkbox(gl, i18n.T("Glossary for the language model")).Key("dict-glossary").Disabled(off).
			Tooltip(i18n.T("Clean-up writes the terms as spelled here, also when recognition heard an alias. A dictionary of up to 30 terms goes in whole; a larger one only with the terms found in what you said."))
	})
}

// dictEmpty is the list's empty state.
func (a *app) dictEmpty() {
	d := &a.dv
	if q := strings.TrimSpace(d.listFor); q != "" {
		emptyState(icons.Magnifer, i18n.T("No term matches “%s”", q), i18n.T("The search looks in terms, aliases and notes."), func() {
			ghostButton(i18n.T("Clear the search")).Key("dict-clear-search").OnClick(func() {
				d.query = ""
				a.bump()
				a.loadDict()
			})
		})
		return
	}
	emptyState(dictionaryIcon, i18n.T("Names and terms you use"),
		i18n.T("Add the names, products and jargon you say: speech recognition expects them, and clean-up writes them as you spell them here."), func() {
			ghostIconButton(icons.Add, i18n.T("Add term")).Key("dict-empty-add").OnClick(func() {
				a.openTerm(store.Term{Enabled: true})
			})
			ghostIconButton(icons.Import, i18n.T("Import…")).Key("dict-empty-import").Label(i18n.T("Import terms")).OnClick(func() {
				a.importTerms()
			})
		})
}

// termRow is a term in the list: its switch, the term, its aliases and
// note, Edit and Delete.
func (a *app) termRow(term store.Term) {

	t := viewTheme()
	row := ui.Row().Key("term-"+term.ID).Style(
		style.Padding(px(t, 6), px(t, sp2)),
		style.Margin(0, px(t, sp4)),
		style.Radius(px(t, radiusControl)),
		style.Gap(px(t, sp2)),
		style.Align(style.Center),
		style.Hover(style.Background(uiTok.Hover)),
	)
	row.Children(func() {
		on := ui.NewSignal(term.Enabled)
		ui.Switch(on, "").Key("on").Label(i18n.T("Use %s", term.Term)).OnChange(func() {
			v := on.Peek()
			tm := term
			tm.Enabled = v
			a.saveTerm(tm, false)
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(px(t, 2))).Children(func() {
			ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
				txAttrs := []style.Attr{style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1)}
				if !term.Enabled {
					txAttrs = append(txAttrs, style.TextColor(uiTok.Text3))
				}
				ui.Text(term.Term).Style(txAttrs...)
				if len(term.Aliases) > 0 {
					truncText(i18n.T("heard as %s", strings.Join(term.Aliases, i18n.T(", ")))).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2), style.Grow(1))
				}
			})
			if term.Note != "" {
				truncText(term.Note).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text3))
			}
		})
		iconButton(icons.Pen2, i18n.T("Edit %s", term.Term)).Key("edit").OnClick(func() {
			a.openTerm(term)
		})
		iconButton(icons.TrashBinMinimalistic, i18n.T("Delete %s", term.Term)).Key("delete").OnClick(func() {
			a.deleteTerm(term)
		})
	})
}

// openTerm opens the term dialog on term (a new one without an id).
func (a *app) openTerm(term store.Term) {
	d := &a.dv
	d.editOpen = true
	d.edit = termEdit{id: term.ID, term: term.Term, aliases: strings.Join(term.Aliases, ", "), note: term.Note,
		enabled: term.Enabled, createdAt: term.CreatedAt, original: term.Term}
	a.bump()
}

func (a *app) termDialog() {

	t := viewTheme()
	d := &a.dv
	openSig := bindSignal(a.rev, &d.editOpen, func(bool) { a.bump() })
	ui.Show(openSig, func() {
		e := &d.edit
		title := i18n.T("Add term")
		if e.id != "" {
			title = i18n.T("Edit term")
		}
		termSig := bindSignal(a.rev, &e.term)
		aliasesSig := bindSignal(a.rev, &e.aliases)
		noteSig := bindSignal(a.rev, &e.note)
		enabledSig := bindSignal(a.rev, &e.enabled)
		dialogFrame("term-dlg", openSig, title, "", 460, func() {
			fieldInfo(i18n.T("Term"), i18n.T("As it must be written: Auralink, Kubernetes, 豆包."), func() {
				ui.TextInput(termSig).Placeholder("Auralink").
					OnChange(func() {
						if e.err != "" {
							e.err = ""
							a.bump()
						}
					}).
					OnSubmit(func() {
						a.submitTerm()
					}).
					Key("term-term").Label(i18n.T("Term as written")).AutoFocus()
			})
			fieldInfo(i18n.T("Aliases"), i18n.T("What speech recognition tends to hear instead, separated by commas: aura link, 奥拉林克. The glossary tells the model to write the term for them."), func() {
				ui.TextInput(aliasesSig).Placeholder(i18n.T("aura link, aura-link")).Key("term-aliases").Label(i18n.T("Aliases of the term"))
			})
			fieldInfo(i18n.T("Note"), i18n.T("For you only: it is sent nowhere."), func() {
				ui.TextArea(noteSig).Key("term-note").Label(i18n.T("Note on the term")).Style(style.MinHeight(px(t, 56)))
			})
			ui.Checkbox(enabledSig, i18n.T("Use this term")).Key("term-enabled")
			ui.Dynamic(func() {
				a.rev.Get()
				if e.err != "" {
					warnLine(e.err)
				}
			})
		}, func() {
			if e.id != "" {
				ghostButton(i18n.T("Delete")).Key("term-delete").OnClick(func() {
					d.editOpen = false
					openSig.Set(false)
					a.deleteTerm(store.Term{ID: e.id, Term: e.original})
				})
			}
			ui.Spacer()
			ui.Button(i18n.T("Cancel")).Key("term-cancel").OnClick(func() {
				d.editOpen = false
				openSig.Set(false)
			})
			primaryButton(i18n.T("Save")).Key("term-save").Disabled(func() bool { a.rev.Get(); return e.saving }).OnClick(func() {
				a.submitTerm()
			})
		})
	})
}

// submitTerm checks and saves the dialog's term.
func (a *app) submitTerm() {
	e := &a.dv.edit
	term := dict.Clean(store.Term{ID: e.id, Term: e.term, Aliases: dict.SplitAliases(e.aliases), Note: e.note, Enabled: e.enabled, CreatedAt: e.createdAt})
	if err := dict.Check(term); err != nil {
		e.err = uitext.TermErrorText(err)
		a.bump()
		return
	}
	e.saving = true
	a.bump()
	a.saveTerm(term, true)
}

// saveTerm writes a term (a new id for a new one); fromDialog closes the
// dialog when it worked, or shows why not.
func (a *app) saveTerm(term store.Term, fromDialog bool) {
	if term.ID == "" {
		term.ID = core.NewID(time.Now())
	}
	if term.CreatedAt.IsZero() {
		term.CreatedAt = time.Now()
	}
	term.UpdatedAt = time.Now()
	repo := a.lib.store.Dictionary()
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := repo.Put(ctx, term)
		a.post(func() {
			if fromDialog {
				a.dv.edit.saving = false
				if err != nil {
					a.dv.edit.err = uitext.TermErrorText(err)
					return
				}
				a.dv.editOpen = false
			} else if err != nil {
				a.toast(uitext.TermErrorText(err))
			}
			a.loadDict()
		})
	})
}

// deleteTerm deletes a term.
func (a *app) deleteTerm(term store.Term) {
	repo := a.lib.store.Dictionary()
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := repo.Delete(ctx, term.ID)
		a.post(func() {
			if err != nil && !errors.Is(err, core.ErrNotFound) {
				a.toast(i18n.T("Could not delete the term: %v", err))
				return
			}
			a.toast(i18n.T("Deleted “%s”", term.Term))
			a.loadDict()
		})
	})
}

// importTerms reads a CSV or text file and merges its terms in.
func (a *app) importTerms() {
	if a.dv.importing {
		return
	}
	chooseImportFile(a, func(path string) { a.importFile(path) })
}

// importFile merges the terms of the file at path into the dictionary.
func (a *app) importFile(path string) {
	a.dv.importing = true
	repo := a.lib.store.Dictionary()
	a.async(func() {
		msg := func() string {
			data, err := os.ReadFile(path)
			if err != nil {
				return i18n.T("Could not import: %v", err)
			}
			terms, skipped, err := dict.Import(data, dict.FormatOf(path))
			if err != nil {
				return i18n.T("Could not import %s: it is not a CSV or text list of terms.", filepath.Base(path))
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			have, err := repo.List(ctx, "")
			if err != nil {
				return i18n.T("Could not import: %v", err)
			}
			put, added, updated := dict.Merge(have, terms)
			now := time.Now()
			for i, tm := range put {
				if tm.ID == "" {
					tm.ID, tm.CreatedAt = core.NewID(now), now.Add(time.Duration(i))
				}
				tm.UpdatedAt = now
				if err := repo.Put(ctx, tm); err != nil {
					return i18n.T("Could not import: %v", err)
				}
			}
			if skipped > 0 {
				return i18n.T("Imported: %d new, %d updated, %d rows skipped.", added, updated, skipped)
			}
			return i18n.T("Imported: %d new, %d updated.", added, updated)
		}()
		a.post(func() {
			a.dv.importing = false
			a.toast(msg)
			a.loadDict()
		})
	})
}

// exportTerms writes every term to a file the user picks.
func (a *app) exportTerms(format string) {
	name := "auralink-dictionary." + format
	chooseExportFile(a, name, func(dst string) { a.exportFile(dst, format) })
}

func (a *app) exportFile(dst, format string) {
	repo := a.lib.store.Dictionary()
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		terms, err := repo.List(ctx, "")
		if err == nil {
			err = os.WriteFile(dst, dict.Export(terms, format), 0o644)
		}
		a.post(func() {
			if err != nil {
				a.toast(i18n.T("Could not export: %v", err))
				return
			}
			a.toast(i18n.N(len(terms), "Exported %d term to %s", "Exported %d terms to %s", len(terms), filepath.Base(dst)))
		})
	})
}
