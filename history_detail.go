package main

// A history entry's details (history_page.go): the result, the original,
// what made it (services, group, sound, times), and deleting it.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/core"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/providers"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// entryService is a service and its model as the details show them: the
// service's name today, and the model it used then; "" for none.
func (a *app) entryService(kind providers.Kind, id, model string) string {
	if id == "" {
		return ""
	}
	p, _ := providers.Setup(a.prefs, kind, id)
	name := uitext.ProviderName(kind, p)
	if name == "" {
		name = id
	}
	if model != "" {
		name += " · " + model
	}
	return name
}

// historyDetail is the details panel of an entry.
func (a *app) historyDetail(e store.Entry) {

	t := viewTheme()
	h := &a.hist
	h.init()
	ui.Column().Key("hist-detail-"+e.ID).Style(style.Padding(px(t, sp3), px(t, sp5), px(t, sp5)), style.Gap(px(t, sp3))).Children(func() {
		// The panel's header: its title, then Show in Finder (with a
		// recording), Delete and Close.
		ui.Row().Style(style.Gap(px(t, sp1)), style.Align(style.Center)).Children(func() {
			sectionHeading(i18n.T("Entry details")).Style(style.Grow(1))
			if e.Audio != "" {
				iconButton(icons.FolderOpen, i18n.T("Show the recording in Finder")).Key("hist-reveal").OnClick(func() {
					revealInFinder(a.lib.store.History().AudioPath(e.Audio))
				})
			}
			iconButton(icons.TrashBinMinimalistic, i18n.T("Delete the entry…")).Key("hist-del-btn").OnClick(func() {
				a.askDeleteEntry(e.ID)
			})
			iconButton(icons.Close, i18n.T("Close")).Key("hist-close").OnClick(func() {
				h.setSel("")
			})
		})
		if e.Error != "" {
			kind, text := noticeError, i18n.T("Failed: %s", uitext.FirstLine(e.Error))
			if e.Status != store.StatusFailed {
				kind, text = noticeWarn, i18n.T("Done with a problem: %s", uitext.FirstLine(e.Error))
			}
			var report func()
			if e.Status == store.StatusFailed {
				report = func() {
					a.reportLink(failure{key: e.ID, title: i18n.T("The dictation failed"), code: codeSession,
						kind: string(e.Kind) + "_failed", where: "History › Entry details", message: e.Error})
				}
			}
			notice("hist-detail-err", kind, text, e.Error, report, nil)
		}
		a.entryRetryButton(e) // history_retry.go
		if s := recordingKeptText(e); s != "" {
			caption(s) // history_cleanup.go
		}
		// The texts there are, each with Copy.
		textBlock := func(key, title, copyLabel, text string) {
			text = strings.TrimSpace(text)
			if text == "" {
				return
			}
			ui.Column().Key(key).Style(style.Gap(px(t, sp1))).Children(func() {
				ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.MinHeight(px(t, 28))).Children(func() {
					sectionTitleText(title).Style(style.Grow(1), style.MinWidth(0))
					iconButton(icons.Copy, copyLabel).Key("copy").OnClick(func() {
						mygoClipboard(text)
						a.toast(i18n.T("Copied"))
					})
				})
				fillCard().Style(style.Padding(px(t, sp2), px(t, sp3))).Children(func() {
					ui.Text(text).Selectable()
				})
			})
		}
		textBlock("hist-result", i18n.T("Result"), i18n.T("Copy the result"), e.Result)
		if e.PromptText != "" {
			textBlock("hist-prompt", i18n.T("Instruction"), i18n.T("Copy the instruction"), e.PromptText)
		}
		if e.SourceText != "" {
			textBlock("hist-source", i18n.T("Selected text"), i18n.T("Copy the selected text"), e.SourceText)
		}
		textBlock("hist-raw", i18n.T("Recognised text"), i18n.T("Copy the recognised text"), e.RawText)

		// The facts: labels as wide as the longest, values in the rest.
		app := e.AppName
		if e.URLHost != "" {
			app += " · " + e.URLHost
		}
		details := [][2]string{{i18n.T("Time"), i18n.DateTime(e.CreatedAt)}, {i18n.T("App"), app}}
		if e.Kind == store.KindTranslate {
			details = append(details, [2]string{i18n.T("Target language"), uitext.TargetLang(e)})
		}
		details = append(details,
			[2]string{i18n.T("Delivery"), uitext.DeliveryLabel(e)},
			[2]string{i18n.T("Speech recognition"), a.entryService(providers.ASR, e.ASRProvider, e.ASRModel)},
			[2]string{i18n.T("Sound optimization"), uitext.SoundText(e)},
			[2]string{i18n.T("Language model"), a.entryService(providers.LLM, e.LLMProvider, e.LLMModel)},
			[2]string{i18n.T("App rule"), uitext.RuleText(e)})
		sections := []struct {
			title string
			rows  [][2]string
		}{
			{i18n.T("Details"), details},
			{i18n.T("Timing"), [][2]string{
				{i18n.T("Recording"), uitext.RecordingTime(e)},
				{i18n.T("Recognition"), uitext.StageTime(e.ASRMS)},
				{i18n.T("Language model"), uitext.StageTime(e.LLMMS)},
				{i18n.T("Total"), uitext.StageTime(e.TotalMS)},
			}},
		}
		sectionGap := [2]float32{sp1, sp4} // above the first heading, above the others
		ui.Box().Key("hist-facts").Style(style.Columns(style.Tracks(style.FitContent(), style.Fr(1))), style.GapX(px(t, sp3)), style.GapY(px(t, sp1))).Children(func() {
			for i, sec := range sections {
				sectionTitleText(sec.title).Style(style.ColumnSpan(2), style.Margin(px(t, sectionGap[min(i, 1)]), 0, px(t, 2), 0))
				for _, r := range sec.rows {
					ui.Text(r[0]).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2))
					vAttrs := []style.Attr{style.FontSize(px(t, fsCaption)), style.MinWidth(0)}
					if r[1] == "" {
						vAttrs = append(vAttrs, style.TextColor(uiTok.Text3))
					}
					ui.Text(uitext.OrDash(r[1])).Key(fmt.Sprintf("hist-fact-%d-%s", i, r[0])).Style(vAttrs...).Selectable()
				}
			}
		})
	})
}

// historyDeleteDialog confirms Delete.
func (a *app) historyDeleteDialog() {
	h := &a.hist
	h.init()
	ui.Show(h.delAskSig, func() {
		dialogFrame("hist-del", h.delAskSig, i18n.T("Delete this entry?"), "", 420, func() {
			ui.Text(i18n.T("Its texts and its recording are deleted. This cannot be undone."))
		}, func() {
			ui.Spacer()
			ui.Button(i18n.T("Cancel")).Key("hist-del-cancel").AutoFocus().OnClick(func() {
				h.delAsk = false
				h.delAskSig.Set(false)
			})
			recordButton(i18n.T("Delete")).Key("hist-del-ok").OnClick(func() {
				h.delAsk = false
				h.delAskSig.Set(false)
				a.deleteHistoryEntry(h.delID)
			})
		})
	})
}

// deleteHistoryEntry deletes an entry and its recording, in the
// background, then tells the history's observers.
func (a *app) deleteHistoryEntry(id string) {
	if id == "" {
		return
	}
	hs := a.lib.store.History()
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hs.Delete(ctx, id)
		a.post(func() {
			if err != nil && !errors.Is(err, core.ErrNotFound) {
				a.toast(i18n.T("Could not delete the entry: %v", err))
				return
			}
			if a.hist.sel == id {
				a.hist.setSel("")
			}
			a.toast(i18n.T("Entry deleted"))
			a.historyChanged() // History, Home and the menu bar read it again (events.go)
		})
	})
}
