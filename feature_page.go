package main

// The feature pages (plan §3.1): Transcribe (/transcribe), Translate
// (/translate) and Rewrite (/rewrite) share one structure: the feature's
// shortcuts (and, on Transcribe, the shared "paste the last result"), the
// services it uses, its own settings (Transcribe's clean-up layers;
// Translate's target language, clean-up and card; Rewrite's instruction
// clean-up and when an answer goes to the card), the user's rules with a
// preview of the whole prompt, and a Try area that runs a session whose
// result stays on the page.
//
// Every change goes through a.updateSettings, which also sends the
// shortcuts to the helper again. A page keeps only what its controls
// edit (the selects' labels, a custom shortcut being typed, the rules
// before they are saved), set again from the settings when they change
// elsewhere; each feature has its own (featureUI).

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/hotkey"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/session"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// transcribeState is the feature pages' view state, one featureUI per
// feature (hotkey.Transcribe, Translate, Rewrite).
type transcribeState struct {
	features map[string]*featureUI
}

// featureUI is a feature page's view state.
type featureUI struct {
	// rows are the shortcuts' controls, paste paste-last's (Transcribe);
	// seen is what they were last set from.
	rows  []keyRow
	paste keyRow
	seen  string
	// asr and llm are the services' selects; svcSeen what they were
	// last set from.
	asr, llm string
	svcSeen  string
	// lang is Translate's target select.
	lang string
	// prompt is the rules as typed; promptSeen the saved value it was
	// last set from; promptDirty an edit not saved yet, promptSeq which
	// edit (its timer saves only the last one).
	prompt      string
	promptSig   *ui.Signal[string]
	promptSeen  string
	promptDirty bool
	promptSeq   int
	preview     bool
	previewSig  *ui.Signal[bool]
	// block says why the Try area's Start did not start.
	block *sessionNotice
}

// fui is feature's page state.
func (a *app) fui(feature string) *featureUI {
	if a.features == nil {
		a.features = map[string]*featureUI{}
	}
	u := a.features[feature]
	if u == nil {
		u = &featureUI{
			promptSig:  ui.NewSignal(""),
			previewSig: ui.NewSignal(false),
		}
		a.features[feature] = u
	}
	if u.promptSig == nil {
		u.promptSig = ui.NewSignal(u.prompt)
	}
	if u.previewSig == nil {
		u.previewSig = ui.NewSignal(u.preview)
	}
	return u
}

// featureKind is a feature's session kind.
func featureKind(feature string) store.Kind {
	switch feature {
	case hotkey.Translate:
		return store.KindTranslate
	case hotkey.Rewrite:
		return store.KindRewrite
	}
	return store.KindTranscribe
}

// ---- The page ----

// transcribePage builds the Transcribe page.
func (a *app) transcribePage() { a.featurePage(hotkey.Transcribe) }

// translatePage builds the Translate page.
func (a *app) translatePage() { a.featurePage(hotkey.Translate) }

// rewritePage builds the Rewrite page.
func (a *app) rewritePage() { a.featurePage(hotkey.Rewrite) }

// featurePage builds a feature's page.
func (a *app) featurePage(feature string) {

	t := viewTheme()
	p := uitext.FeaturePrefix(feature)
	pageHeader(uitext.FeatureTitle(feature), nil)
	var lastTick time.Time
	ui.OnFrame(func(f ui.Frame) bool {
		if a.sess.Try && a.sess.State == session.Recording {
			if lastTick.IsZero() || f.Now.Sub(lastTick) >= 250*time.Millisecond {
				lastTick = f.Now
				a.bumpLive() // the clock (tryRecording)
			}
		} else {
			lastTick = time.Time{}
		}
		return true
	})
	ui.ScrollView().Key(p+"-scroll").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Padding(0, px(t, sp6), px(t, sp6)), s.Gap(px(t, sp3)), s.MaxWidth(px(t, 880))).Children(func() {
			switch feature {
			case hotkey.Translate:
				caption(i18n.T("Select text and press the shortcut to translate it in place; with nothing selected, speak, and the translation is typed where your cursor is."))
			case hotkey.Rewrite:
				caption(i18n.T("Select text and say how to change it (\"shorter\", \"more formal\"); with nothing selected, say what to write. The answer goes where your cursor is."))
			default:
				caption(i18n.T("Press a shortcut anywhere, speak, and the text is typed where your cursor is."))
			}
			a.featureShortcuts(feature)
			a.featureServices(feature)
			switch feature {
			case hotkey.Translate:
				a.translateSettings()
			case hotkey.Rewrite:
				a.rewriteSettings()
			default:
				a.trEnhance()
			}
			a.featureRules(feature)
			a.featureTry(feature)
		})
	})
}
