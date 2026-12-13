package main

// The History page (/history, plan §2.3): finished sessions by feature
// (Transcribe, Translate, Rewrite), newest first, searchable (the store's
// full-text index), and the details of one in a side panel beside the
// list, or over it when the window is narrow: its texts to copy, where it
// went, the services and models, the time of each stage, why it failed,
// its recording in Finder, and Delete. An entry's context menu has the
// same (history_menu.go).
//
// The History settings dialog (history_settings.go) holds what the
// history keeps: its recordings and the automatic clean-up.
//
// The page keeps the entries of its tab and search in memory, read in the
// background when it shows, when the tab or the search changes, and when a
// session keeps an entry (historyChanged).

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// historyLimit is how many entries the list holds at most: the newest.
const historyLimit = 500

// Widths of the details panel and of the list beside it (DIPs at 100 %):
// under both, the panel shows over the list. Both fit beside the sidebar
// in the default window (800 wide: a 600-wide page) and beside the rail in
// the smallest (680).
const (
	historyPanelW   = 290
	historyListMinW = 300
)

// historyState is the History page's view state.
type historyState struct {
	hist      historyView
	histSet   histSettingsState // history_settings.go
	histClean histCleanState    // history_cleanup.go
}

// historyView is the History page's state.
type historyView struct {
	tab      int // the kind shown: an index in store.Kinds
	tabSig   *ui.Signal[int]
	query    string // the search field
	querySig *ui.Signal[string]
	// list holds the entries read for listFor (the kind and the search),
	// "" before the first read; seq numbers the reads, so that only the
	// last one lands.
	list    []store.Entry
	listFor string
	seq     int
	loading bool
	stale   bool   // an entry changed while the page was not shown
	err     string // the last read's error
	sel     string // the entry in the details panel
	selSig  *ui.Signal[string]
	keyRow  string // the row clicked last: ⌘C and ⌫ act on it (historyKeys)
	// The Delete dialog: open, and the entry it deletes.
	delAsk    bool
	delAskSig *ui.Signal[bool]
	delID     string
	retry     entryRetry // the entry made again from its recording (history_retry.go)
}

func (h *historyView) init() {
	if h.tabSig == nil {
		h.tabSig = ui.NewSignal(h.tab)
	}
	if h.querySig == nil {
		h.querySig = ui.NewSignal(h.query)
	}
	if h.selSig == nil {
		h.selSig = ui.NewSignal(h.sel)
	}
	if h.delAskSig == nil {
		h.delAskSig = ui.NewSignal(h.delAsk)
	}
}

func (h *historyView) setSel(id string) {
	h.init()
	h.sel = id
	h.selSig.Set(id)
}

// revealInFinder shows a file in Finder; tests replace it.
var revealInFinder = func(path string) { mygo.Shell.ShowItemInFolder(path) }

// historyKind is the kind of the tab shown.
func (h *historyView) kind() store.Kind {
	return store.Kinds[min(max(h.tab, 0), len(store.Kinds)-1)]
}

// wants says what the list should hold: the kind and the search.
func (h *historyView) wants() string {
	return string(h.kind()) + "\x00" + strings.TrimSpace(h.query)
}

// selected is the entry in the details panel, nil for none.
func (h *historyView) selected() *store.Entry {
	if h.sel == "" {
		return nil
	}
	for i := range h.list {
		if h.list[i].ID == h.sel {
			return &h.list[i]
		}
	}
	return nil
}

// loadHistory reads the entries of the tab and the search in the
// background.
func (a *app) loadHistory() {
	h := &a.hist
	h.seq++
	h.loading, h.stale = true, false
	seq, kind, search, want := h.seq, h.kind(), strings.TrimSpace(h.query), h.wants()
	hs := a.lib.store.History()
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		list, err := hs.List(ctx, store.HistoryQuery{Kind: kind, Search: search, Limit: historyLimit})
		a.post(func() {
			if seq != a.hist.seq {
				return // a newer read is on its way
			}
			h := &a.hist
			h.loading, h.listFor = false, want
			if err != nil {
				h.err = err.Error()
				return
			}
			h.list, h.err = list, ""
			if h.selected() == nil {
				h.setSel("")
			}
		})
	})
}

// historyChanged runs when the history changed (an entry kept, changed
// or deleted, a try ended): the observers of onHistory (events.go) hear
// of it.
func (a *app) historyChanged() {
	for _, fn := range a.onHistory {
		fn()
	}
}

// historyReload reads the history again now when the page shows, else
// when it shows next.
func (a *app) historyReload() {
	if a.currentPage() == "history" {
		a.loadHistory()
		return
	}
	a.hist.stale = true
}

// historyShown runs when the router goes to the History page (pageShown).
func (a *app) historyShown() { a.loadHistory() }

// historyPage builds the page.
func (a *app) historyPage() {

	t := viewTheme()
	h := &a.hist
	h.init()
	// Sync programmatic changes to tab/query/sel into signals and trigger
	// initial load or reload after stale.
	loadIfNeeded := func() {
		if !h.loading && (h.listFor == "" || h.stale) {
			a.loadHistory()
		}
	}
	loadIfNeeded()
	ui.Watch(a.rev.Get, func(_, _ int) {
		if h.tabSig.Peek() != h.tab {
			h.tabSig.Set(h.tab)
		}
		if h.querySig.Peek() != h.query {
			h.querySig.Set(h.query)
		}
		if h.selSig.Peek() != h.sel {
			h.selSig.Set(h.sel)
		}
		loadIfNeeded()
	})
	var lastMin time.Time
	ui.OnFrame(func(f ui.Frame) bool {
		if len(h.list) > 0 {
			if lastMin.IsZero() {
				lastMin = f.Now
			} else if f.Now.Sub(lastMin) >= time.Minute {
				lastMin = f.Now
				a.bump()
			}
		} else {
			lastMin = time.Time{}
		}
		return true
	})
	pageHeader(i18n.T("History"), func() {
		ui.Dynamic(func() {
			a.rev.Get()
			if n := len(h.list); n > 0 {
				label := i18n.N(n, "%d entry", "%d entries", n)
				if n >= historyLimit {
					label = i18n.T("Newest %d", n)
				}
				caption(label).Style(s.SingleLine(true))
			}
		})
	})
	ui.Row().Style(s.Padding(px(t, sp1), px(t, sp6), px(t, sp3)), s.Gap(px(t, sp2)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		tabs := []string{i18n.T("Transcribe"), i18n.T("Translate"), i18n.T("Rewrite")}
		ui.Segmented(h.tabSig, tabs...).Key("hist-tab").Label(i18n.T("Feature")).Style(s.NoShrink(true)).OnChange(func() {
			h.tab = h.tabSig.Peek()
			h.setSel("")
			a.loadHistory()
		})
		searchField("hist-search", h.querySig, i18n.T("Search"), px(t, 360)).Label(i18n.T("Search the history")).OnChange(func() {
			h.query = h.querySig.Peek()
			a.loadHistory()
		})
		a.historySettingsButton() // history_settings.go
	})
	a.historyFolderNotice()
	ui.Show(func() bool {
		a.rev.Get()
		return !a.prefs.Privacy.KeepHistory
	}, func() {
		ui.Column().Style(s.Padding(0, px(t, sp6), px(t, sp3)), s.NoShrink(true)).Children(func() {
			notice("hist-off", noticeInfo, i18n.T("History is off: new results are not kept."), "", func() {
				ghostButton(i18n.T("Privacy settings")).Key("hist-privacy").OnClick(func() {
					a.navigate("/settings/privacy")
				})
			}, nil)
		})
	})
	ui.Show(func() bool {
		a.rev.Get()
		return h.err != ""
	}, func() {
		ui.Column().Style(s.Padding(0, px(t, sp6), px(t, sp3)), s.NoShrink(true)).Children(func() {
			notice("hist-err", noticeError, i18n.T("Could not read the history."), h.err, func() {
				a.reportLink(failure{key: "history", title: i18n.T("Could not read the history."), code: codeHistory,
					kind: kindHistoryRead, where: "History", message: h.err})
				ghostButton(i18n.T("Try again")).Key("hist-retry").OnClick(func() {
					a.loadHistory()
				})
			}, nil)
		})
	})
	w := px(t, historyPanelW)
	items := ui.NewMemoFunc(func() []store.Entry {
		a.rev.Get()
		return h.list
	}, func(_, _ []store.Entry) bool { return false })
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			// Built again only as the list shows or goes: a bump (a
			// minute passed, a session changed) keeps the list, its
			// scroll and its focus; its rows follow items by their keys.
			ui.DynamicOn(func() string {
				a.rev.Get()
				switch {
				case h.listFor == "":
					return "loading"
				case len(h.list) == 0:
					return "empty " + h.listFor // its words follow the tab and the search
				}
				return "list"
			}, func(state string) {
				switch {
				case state == "loading":
					// The first read is on its way: no empty state yet.
				case state != "list":
					a.historyEmpty()
				default:
					l := ui.List(items, func(e store.Entry) string { return e.ID }, func(e store.Entry, _ ui.ListRow) {
						a.historyRow(e)
					}).Key("hist-list").Style(s.Grow(1), s.MinHeight(0), s.Gap(px(t, 2)), s.Padding(0, 0, px(t, sp4)))
					// The list holds the keyboard for its rows (⌘C, ⌫ on the
					// row clicked last), without a ring: a click is not
					// keyboard navigation (macOS draws none then).
					l.Focusable().FocusRing(false).Label(i18n.T("History"))
					a.historyKeys(l)
				}
			})
		})
		ui.Dynamic(func() {
			a.rev.Get()
			h.selSig.Get()
			sel := h.selected()
			if sel == nil {
				return
			}
			inline := a.pageWidth()-w >= px(t, historyListMinW)
			closePanel := func() {
				if !h.delAsk { // a click in the Delete dialog is outside the drawer
					h.setSel("")
				}
			}
			sidePanel("hist-detail", w, inline, i18n.T("Entry details"), closePanel, func() {
				a.historyDetail(*sel)
			})
		})
	})
	a.historyDeleteDialog()
	a.historySettingsDialog()
}

// historyEmpty is the list's empty state: nothing kept yet for the tab,
// or nothing matching the search.
func (a *app) historyEmpty() {
	h := &a.hist
	h.init()
	if q := strings.TrimSpace(h.query); q != "" {
		if r := []rune(q); len(r) > 40 {
			q = string(r[:40]) + "…"
		}
		emptyState(icons.Magnifer, i18n.T("Nothing matches “%s”", q),
			i18n.T("The search looks in what was said, selected and written."), func() {
				ghostButton(i18n.T("Clear the search")).Key("hist-clear").OnClick(func() {
					h.query = ""
					h.querySig.Set("")
					a.loadHistory()
				})
			})
		return
	}
	switch h.kind() {
	case store.KindTranslate:
		emptyState(translateIcon, i18n.T("No translations yet"),
			i18n.T("Select text, or speak, and press your Translate shortcut: each translation shows up here with its source."), func() {
				ghostButton(i18n.T("Set up Translate")).Key("hist-setup-tl").OnClick(func() {
					a.navigate("/translate")
				})
			})
	case store.KindRewrite:
		emptyState(rewriteIcon, i18n.T("No rewrites yet"),
			i18n.T("Press your Rewrite shortcut and say what to write, or how to change the selected text: each answer shows up here with your instruction."), func() {
				ghostButton(i18n.T("Set up Rewrite")).Key("hist-setup-rw").OnClick(func() {
					a.navigate("/rewrite")
				})
			})
	default:
		emptyState(icons.History, i18n.T("No transcriptions yet"),
			i18n.T("Press your Transcribe shortcut and speak: each result shows up here, to find and copy again."), func() {
				ghostButton(i18n.T("Set up Transcribe")).Key("hist-setup-tr").OnClick(func() {
					a.navigate("/transcribe")
				})
			})
	}
}

// historyRow is an entry in the list: the first line of its result (why
// it failed, when it did), its marks, and when, in which app and how long
// it was spoken. A click shows its details, or hides them; its context
// menu copies, shows or deletes it.
func (a *app) historyRow(e store.Entry) {

	t := viewTheme()
	h := &a.hist
	h.init()
	title, failed := uitext.EntryTitle(e)
	row := ui.ButtonBase().Key("hist-row-"+e.ID).Style(
		s.Padding(px(t, sp2), px(t, sp2)),
		s.Margin(0, px(t, sp4)),
		s.Radius(px(t, radiusControl)),
		s.Gap(px(t, sp2)),
		s.Align(s.Start),
		s.Dynamic(func() s.Attr {
			if h.selSig.Get() == e.ID {
				return s.Background(uiTok.Pressed)
			}
			return s.Hover(s.Background(uiTok.Hover))
		}),
	).Label(title)
	row.OnClick(func() {
		// The keys act on the row clicked last (historyKeys): the list
		// takes the keyboard as a click in it does on the Mac, the row
		// itself only under Full Keyboard Access. The row does not take
		// it itself (Focus): that drew a focus ring and scrolled the row
		// into view, over the row under it (VoxtMini, threads/204-user-1213).
		h.keyRow = e.ID
		if h.sel == e.ID {
			h.setSel("")
		} else {
			h.setSel(e.ID)
		}
	})
	a.entryMenu(row, e, true, func() { h.setSel(e.ID) }) // history_menu.go
	row.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(px(t, 3))).Children(func() {
			ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
				txAttrs := []s.Attr{s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1)}
				if failed {
					txAttrs = append(txAttrs, s.TextColor(uiTok.Text2))
				}
				ui.Text(title).Style(txAttrs...)
				ui.Dynamic(func() {
					a.rev.Get()
					a.entryStatus(e) // history_retry.go
				})
			})
			// "3 min ago": the row stays while its entry does.
			ui.Text(func() string { a.rev.Get(); return uitext.EntryMeta(e) }).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text3), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
		})
	})
}

// entryMarks are an entry's status marks: failed or cancelled, or left
// in the answer card, or copied from it.
func entryMarks(e store.Entry) {
	switch e.Status {
	case store.StatusFailed:
		tagChip(i18n.T("Failed")).Style(s.TextColor(uiTok.Danger)).Tooltip(i18n.T("No recording was kept, so it cannot be retried"))
		return
	case store.StatusCancelled:
		tagChip(i18n.T("Cancelled"))
		return
	}
	switch e.Delivery {
	case "paste":
		tagChip(i18n.T("Not confirmed")).Tooltip(i18n.T("Pasted with ⌘V, but the field did not show it: it may not be there"))
	case "card":
		tagChip(i18n.T("Not inserted")).Tooltip(i18n.T("Shown in the answer card, and not inserted"))
	case "copy":
		tagChip(i18n.T("Copied")).Tooltip(i18n.T("Copied from the answer card"))
	}
}

// historyKeys gives the list ⌘C and ⌫ for the row clicked last (keyRow),
// as a focused row takes them (entryMenu): a click on a row focuses the
// list, the row itself only under Full Keyboard Access.
func (a *app) historyKeys(l ui.Element) {
	c := ui.Current()
	h := &a.hist
	entry := func() (store.Entry, bool) {
		for _, e := range h.list {
			if e.ID == h.keyRow {
				return e, true
			}
		}
		return store.Entry{}, false
	}
	// On macOS ⌘C is the Edit menu's Copy, which comes as the command
	// "copy" to the focused element; elsewhere (and in tests) as a key.
	l.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind != ui.InputCommand || ev.Text != "copy" {
			return
		}
		if e, ok := entry(); ok && entryCopyText(e) != "" {
			c.WriteClipboard(entryCopyText(e))
			a.toast(i18n.T("Copied"))
		}
	})
	l.OnKey(func(k ui.KeyEvent) bool {
		e, ok := entry()
		if !ok {
			return false
		}
		switch {
		case k.Mods == ui.Cmd && k.Key == ui.KeyC:
			if text := entryCopyText(e); text != "" {
				a.copyEntry(text)
				return true
			}
		case k.Mods == 0 && (k.Key == ui.KeyBackspace || k.Key == ui.KeyDelete):
			a.askDeleteEntry(e.ID)
			return true
		}
		return false
	})
}
