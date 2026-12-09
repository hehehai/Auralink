package main

// Retry (重试) and Transcribe again (重新识别): a history entry made
// again from its recording (session.Retry), in the background, one at a
// time. A failed entry, or one that kept no text, offers Retry on its
// row (in place of the Failed mark), in its details and in its context
// menu; any other entry with a recording offers Transcribe again in its
// details and menu. The row and the details show the progress; the entry
// updates in place, and nothing is inserted (Copy takes the new text).
// The overlay's notice of a failed recognition opens the entry in History
// and retries it. From VoxtNew (4d5d5f62, 6443e13a).

import (
	"context"
	"errors"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/providers"
	"github.com/hehehai/Auralink/internal/session"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// entryRetry is the retry running: its entry and stage ("" for none).
type entryRetry struct {
	id    string
	stage session.State
}

// retryWanted: the entry failed or kept no text, so its recording is
// worth recognising again (Retry, not Transcribe again).
func retryWanted(e store.Entry) bool {
	_, failed := uitext.EntryTitle(e)
	return failed || e.Status == store.StatusFailed
}

// retryLabel is the action's name for the entry: Retry for one that
// failed, Transcribe again for the others.
func retryLabel(e store.Entry) string {
	if retryWanted(e) {
		return i18n.T("Retry")
	}
	return i18n.T("Transcribe again")
}

// retryStageText says what a retry does now.
func retryStageText(st session.State) string {
	if st == session.Composing {
		return i18n.T("Cleaning up…")
	}
	return i18n.T("Recognising…")
}

// retryBlocker says what a retry of a kind's entry lacks (memory only):
// a speech service (even to translate: the recording is recognised
// again), and the language model Translate and Rewrite need; "" for
// nothing.
func (a *app) retryBlocker(kind store.Kind) string {
	f := providers.FeatureOf(a.prefs, string(kind))
	if _, ok := providers.Choose(a.prefs, providers.ASR, f.ASR, a.hasKey); !ok {
		return i18n.T("No speech service is set up.")
	}
	if _, ok := providers.Choose(a.prefs, providers.LLM, f.LLM, a.hasKey); !ok && kind != store.KindTranscribe {
		return i18n.T("No language model is set up.")
	}
	return ""
}

// retryEntry makes the entry again from its recording, in the
// background; History's row and details show the progress, a toast the
// end.
func (a *app) retryEntry(e store.Entry) {
	if a.mgr == nil || a.hist.retry.id != "" || e.Audio == "" {
		return
	}
	if msg := a.retryBlocker(e.Kind); msg != "" {
		a.toast(msg)
		return
	}
	a.hist.retry = entryRetry{id: e.ID, stage: session.Recognizing}
	a.bump()
	a.step("retry_entry")
	mgr := a.mgr
	a.async(func() {
		out, err := mgr.Retry(context.Background(), session.RetryRequest{Entry: e, OnStage: func(st session.State) {
			a.post(func() {
				if a.hist.retry.id == e.ID {
					a.hist.retry.stage = st
				}
			})
		}})
		a.post(func() {
			a.hist.retry = entryRetry{}
			switch {
			case err == nil:
				a.toast(i18n.T("Recognised again in %s", uitext.StageTime(out.TotalMS)))
			case errors.Is(err, session.ErrNoRecording):
				a.toast(i18n.T("The recording is gone."))
			case errors.Is(err, session.ErrRetrying):
				a.toast(i18n.T("Another entry is being retried."))
			default:
				msg, _ := uitext.ProviderErrorText(err)
				a.toast(i18n.T("Retry failed: %s", msg))
			}
			a.historyChanged()
		})
	})
}

// retryFromNotice opens a session's entry in History and retries it (the
// overlay's notice of a failed recognition): the entry is read first, as
// the session wrote it.
func (a *app) retryFromNotice(id string) {
	hs := a.lib.store.History()
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		e, err := hs.Get(ctx, id)
		a.post(func() {
			if err != nil {
				a.toast(i18n.T("The entry is gone."))
				return
			}
			a.showMainWindow()
			a.openHistoryEntry(e)
			a.retryEntry(e)
		})
	})
}

// entryStatus is a History row's marks: while it retries, the stage;
// Retry in place of Failed for an entry with a recording; else its marks.
func (a *app) entryStatus(e store.Entry) {
	c := ui.Current()
	t := c.Theme()
	switch {
	case a.hist.retry.id == e.ID:
		ui.Row().Key("hist-retrying").Style(s.Gap(px(t, 4)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Spinner().Style(s.Width(px(t, 12)), s.Height(px(t, 12)))
			ui.Text(retryStageText(a.hist.retry.stage)).Style(s.FontSize(px(t, fsMicro)), s.TextColor(uiTok.Text2), s.SingleLine(true))
		})
	case e.Audio != "" && retryWanted(e):
		disabled := a.hist.retry.id != ""
		attrs := []s.Attr{
			s.Padding(px(t, 1), px(t, 6)),
			s.Radius(px(t, 4)),
			s.Gap(px(t, 3)),
			s.Align(s.Center),
			s.NoShrink(true),
			s.Background(uiTok.Hover),
		}
		if !disabled {
			attrs = append(attrs, s.Hover(s.Background(uiTok.Pressed)))
		}
		b := ui.ButtonBase().Key("hist-retry-chip").Style(attrs...).
			Label(i18n.T("Retry")).Tooltip(i18n.T("Recognise its recording again")).Disabled(disabled)
		b.Children(func() {
			ui.Icon(icons.Refresh.Linear).Style(s.Width(px(t, 11)), s.Height(px(t, 11)), s.TextColor(uiTok.Danger))
			ui.Text(i18n.T("Retry")).Style(s.FontSize(px(t, fsMicro)), s.TextColor(uiTok.Danger), s.SingleLine(true))
		})
		b.OnClick(func() {
			a.retryEntry(e)
		})
	default:
		entryMarks(e)
	}
}

// entryRetryButton is the details' Retry or Transcribe again, or the
// progress while it runs; nothing for an entry without a recording.
func (a *app) entryRetryButton(e store.Entry) {

	t := viewTheme()
	if e.Audio == "" {
		return
	}
	ui.Dynamic(func() {
		a.rev.Get()
		if a.hist.retry.id == e.ID {
			ui.Row().Key("hist-detail-retrying").Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
				ui.Spinner().Style(s.Width(px(t, 16)), s.Height(px(t, 16)))
				caption(retryStageText(a.hist.retry.stage))
			})
			return
		}
		label := retryLabel(e)
		b := secondaryIconButton(icons.Refresh, label).Key("hist-detail-retry").Label(label).Disabled(a.hist.retry.id != "")
		if !retryWanted(e) {
			b.Tooltip(i18n.T("Recognise its recording again: the entry gets the new text, nothing is inserted"))
		}
		b.OnClick(func() {
			a.retryEntry(e)
		})
	})
}
