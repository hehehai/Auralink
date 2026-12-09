package main

// The context menu of a history entry, on History's rows and Home's recent
// results: Copy (its result), Copy the recognised text (when there is
// one and it is not the result), Show details, Show the recording in
// Finder and Retry or Transcribe again (with a recording), and Delete (confirmed by
// historyDeleteDialog). On History a focused row takes ⌘C and ⌫ too. The
// recognised text and the recording are VoxtNew's (f380cdcf).

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/store"
)

// entryCopyText is what Copy puts on the clipboard: the entry's result (as
// the details' "Copy the result" and Home's copy button), "" for none.
func entryCopyText(e store.Entry) string { return strings.TrimSpace(e.Result) }

// entryRawCopy is the recognised text the menu offers apart: "" when
// there is none or Copy copies it already.
func entryRawCopy(e store.Entry) string {
	if raw := strings.TrimSpace(e.RawText); raw != entryCopyText(e) {
		return raw
	}
	return ""
}

// entryMenu gives row an entry's context menu; details shows the entry's
// details, as a click on the row does. keys adds ⌘C and ⌫ while the row
// has the focus, and shows them by the items.
func (a *app) entryMenu(row ui.Element, e store.Entry, keys bool, details func()) {
	c := ui.Current()
	text, raw := entryCopyText(e), entryRawCopy(e)
	row.ContextMenu(func(m *ui.Menu) {
		cp := m.Item(i18n.T("Copy")).Disabled(text == "").OnClick(func() {
			a.copyEntry(text)
		})
		if keys {
			cp.Shortcut(ui.Cmd, ui.KeyC)
		}
		if raw != "" {
			m.Item(i18n.T("Copy the recognised text")).OnClick(func() {
				a.copyEntry(raw)
			})
		}
		m.Item(i18n.T("Show details")).OnClick(func() {
			details()
		})
		if e.Audio != "" {
			m.Item(i18n.T("Show the recording in Finder")).OnClick(func() {
				revealInFinder(a.lib.store.History().AudioPath(e.Audio))
			})
			m.Item(retryLabel(e)).Disabled(a.hist.retry.id != "").OnClick(func() {
				a.retryEntry(e) // history_retry.go
			})
		}
		m.Separator()
		del := m.Item(i18n.T("Delete")).OnClick(func() {
			a.askDeleteEntry(e.ID)
		})
		if keys {
			del.Shortcut(0, ui.KeyBackspace)
		}
	})
	if !keys {
		return
	}
	// On macOS ⌘C is the Edit menu's Copy, which comes as the command
	// "copy" to the focused element; elsewhere (and in tests) as a key.
	row.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind != ui.InputCommand || ev.Text != "copy" || text == "" {
			return
		}
		c.WriteClipboard(text)
		a.toast(i18n.T("Copied"))
	})
	row.OnShortcut(ui.Cmd, ui.KeyC, func() {
		if text != "" {
			a.copyEntry(text)
		}
	})
	row.OnShortcut(0, ui.KeyBackspace, func() {
		a.askDeleteEntry(e.ID)
	})
	row.OnShortcut(0, ui.KeyDelete, func() {
		a.askDeleteEntry(e.ID)
	})
}

// copyEntry copies an entry's text, as the details' copy buttons do.
func (a *app) copyEntry(text string) {
	mygoClipboard(text)
	a.toast(i18n.T("Copied"))
}

// askDeleteEntry opens the Delete dialog (historyDeleteDialog) for an
// entry.
func (a *app) askDeleteEntry(id string) {
	a.hist.init()
	a.hist.delAsk, a.hist.delID = true, id
	a.hist.delAskSig.Set(true)
}
