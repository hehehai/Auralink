package main

// The setup guide's steps (onboarding.go): welcome, the services, a try,
// and what else there is.

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/hotkey"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/providers"
	"github.com/hehehai/Auralink/internal/session"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// obRow is a line of the guide: an icon, a title and a line under it.
func obRow(key string, ic icons.Icon, title, detail string) {

	t := viewTheme()
	ui.Row().Key(key).Style(s.Gap(px(t, sp3)), s.Align(s.Start), s.Padding(px(t, 6), 0)).Children(func() {
		ui.Icon(ic.Linear).Style(s.Width(px(t, 20)), s.Height(px(t, 20)), s.TextColor(uiTok.Text2), s.NoShrink(true))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(px(t, 2))).Children(func() {
			ui.Text(title).Style(s.FontWeight(600))
			if detail != "" {
				ui.Text(detail).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text2))
			}
		})
	})
}

// obWelcomeStep is the privacy promise (plan §6).
func (a *app) obWelcomeStep() {
	obRow("ob-p-services", providersIcon, i18n.T("Your audio and text go only to the services you set up"),
		i18n.T("Auralink has no server of its own, no account and no analytics. Each service's own privacy terms apply to what it receives."))
	obRow("ob-p-keys", icons.KeyMinimalisticSquare, i18n.T("Keys stay in this Mac's Keychain"),
		i18n.T("Never in Auralink's settings, history or logs."))
	obRow("ob-p-local", icons.Database, i18n.T("History stays on this Mac"),
		i18n.T("Results (and, if you choose, their recordings) are kept here only. Turn them off in Settings → Privacy."))
	obRow("ob-p-urls", appEnhancementIcon, i18n.T("Browser addresses only pick a scene"),
		i18n.T("With App enhancement, the address of the tab in front chooses a group of rules; it is never sent to a model."))
}

// obLLMPresets are the language models the guide offers: those set up,
// then a few that suit most people.
var obLLMPresets = []string{"deepseek", "dashscope", "volcengine", "openai"}

// obServicesStep lists the speech services and a few language models as
// the Model services page's cards: a click opens the same dialog (key,
// endpoint, model, Test connection).
func (a *app) obServicesStep() {
	c := ui.Current()
	t := viewTheme()
	// The cards' width follows the window's (built again as it changes).
	ui.DynamicOn(func() float32 {
		sz := c.Size().Get()
		dw, _ := onboardingDialogSize(t, sz.Width, sz.Height)
		room := dw - px(t, 2*obPadX) - px(t, 4) // the column's padding, rounding
		cols := max(1, int((room+px(t, sp3))/(px(t, obCardMinW)+px(t, sp3))))
		return (room - px(t, sp3)*float32(cols-1)) / float32(cols)
	}, a.obServicesCards)
}

// obServicesCards is the services step's sections, its cards cardW wide.
func (a *app) obServicesCards(cardW float32) {
	t := viewTheme()
	for _, kind := range []providers.Kind{providers.ASR, providers.LLM} {
		ready := providers.Ready(a.prefs, kind, a.hasKey)
		title := i18n.T("Speech recognition")
		if kind == providers.LLM {
			title = i18n.T("Language model")
		}
		ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center), s.Margin(px(t, sp2), 0, 0, 0)).Children(func() {
			sectionTitleText(title)
			if len(ready) > 0 {
				statusMark(icons.CheckCircle, tok(t).Success, i18n.T("Ready: %s", uitext.ProviderName(kind, ready[0])))
			}
		})
		if len(ready) == 0 {
			if kind == providers.ASR {
				caption(i18n.T("Turns what you say into text. Every feature needs one to work by voice."))
			} else {
				caption(i18n.T("Cleans up, translates and rewrites the text. Without one, Transcribe types the text as recognised."))
			}
		}
		var list []providers.Preset
		for _, pr := range providers.Presets(kind) {
			_, set := providers.Setup(a.prefs, kind, pr.ID)
			if kind == providers.ASR || set {
				list = append(list, pr)
			}
		}
		if kind == providers.LLM {
			for _, id := range obLLMPresets {
				if _, set := providers.Setup(a.prefs, kind, id); set {
					continue
				}
				if pr, ok := providers.LookupPreset(kind, id); ok {
					list = append(list, pr)
				}
			}
		}
		ui.Row().Key("ob-cards-"+string(kind)).Style(s.Wrap(true), s.Gap(px(t, sp3)), s.Align(s.Start)).Children(func() {
			for _, pr := range list {
				a.providerCard(kind, pr, cardW) // providers_page.go
			}
		})
	}
}

// obTryStep is a try step: the shortcut, a sample, the Try area, and
// the result once it passed.
func (a *app) obTryStep() {

	t := viewTheme()
	kind, _ := obStepKind(a.ob.step)
	feature := string(kind)
	step := a.ob.step
	// The shortcut.
	ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center), s.Wrap(true)).Children(func() {
		hs := hotkey.HotkeysOf(a.prefs.Features, feature)
		if len(hs) == 0 {
			caption(i18n.T("%s has no shortcut: use Start, and add one on its page.", uitext.KindTitle(kind)))
			return
		}
		caption(i18n.T("Shortcut"))
		h := hs[0]
		ui.Text(uitext.HotkeyText(h.Keys)).Style(s.FontSize(px(t, fsCaption)), s.Font("monospace"), s.Padding(px(t, 2), px(t, 8)), s.Radius(px(t, 4)), s.Background(uiTok.Hover))
		caption(uitext.TriggerHowText(h.Trigger))
		if hotkey.NeedsTap(h) && !a.hotkeys.Installed {
			warnLine(i18n.T("This shortcut works once Auralink may use Accessibility; Start works now."))
		}
	})
	if a.ob.passed[step] {
		notice("ob-passed", noticeOK, i18n.T("It works. Continue, or try again."), "", nil, nil)
	}
	// A sample.
	switch kind {
	case store.KindTranscribe:
		obSample("ob-sample", i18n.T("Read this, or say anything"), i18n.T("Um, so the design review moves to Thursday afternoon, no, Friday morning, and I'll send the agenda tonight."), nil)
	case store.KindTranslate:
		target := session.TranslateTarget(a.prefs, i18n.Locale(), "")
		sample := i18n.T("Let's go camping in the mountains this weekend; remember to bring a warm jacket and a torch.")
		obSample("ob-sample", i18n.T("Sample text · into %s", uitext.TargetLanguageLabel(target)), sample, func() {
			ui.Button(i18n.T("Translate this text")).Key("ob-translate-sample").Disabled(a.sess.State.Live()).OnClick(func() {
				a.obTry(sample)
			})
		})
	case store.KindRewrite:
		obSample("ob-sample", i18n.T("Say, for example"), i18n.T("Write a short note to the team saying I'll be ten minutes late to the stand-up."), nil)
	}
	if a.ob.hint != "" {
		warnLine(a.ob.hint)
	}
	id := a.ob.tries[step]
	a.tryCard(tryOpts{
		prefix: "ob-" + uitext.FeaturePrefix(feature), feature: feature, mine: id != "" && a.sess.ID == id,
		block: &a.ob.block, start: func() *sessionNotice { return a.obTry("") },
	})
}

// obSample is a sample text in a grey card, with a title and an action.
func obSample(key, title, text string, action func()) {

	t := viewTheme()
	fillCard().Key(key).Style(s.Padding(px(t, sp3), px(t, sp4)), s.Gap(px(t, sp2))).Children(func() {
		ui.Text(title).Style(s.FontSize(px(t, fsCaption)), s.FontWeight(600), s.TextColor(uiTok.Text2))
		ui.Text(text).Selectable()
		if action != nil {
			ui.Row().Children(action)
		}
	})
}

// obMoreStep introduces App enhancement and the dictionary, and lists
// the shortcuts.
func (a *app) obMoreStep() {

	t := viewTheme()
	feature := func(key string, ic icons.Icon, title, about, button, path string) {
		card().Key(key).Children(func() {
			ui.Row().Style(s.Gap(px(t, sp3)), s.Align(s.Start)).Children(func() {
				ui.Icon(ic.Linear).Style(s.Width(px(t, 20)), s.Height(px(t, 20)), s.TextColor(uiTok.Text2), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(px(t, sp2))).Children(func() {
					ui.Text(title).Style(s.FontWeight(600))
					caption(about)
					ui.Row().Children(func() {
						ui.Button(button).Key(key + "-open").OnClick(func() {
							a.closeOnboarding()
							a.navigate(path)
						})
					})
				})
			})
		})
	}
	feature("ob-ae", appEnhancementIcon, i18n.T("App enhancement"),
		i18n.T("Rules by app or website: a casual tone in chats, a formal one in mail, Return pressed after inserting in a messenger. The overlay shows which group applies."),
		i18n.T("Open App enhancement"), "/app-enhancement")
	feature("ob-dict", dictionaryIcon, i18n.T("Dictionary"),
		i18n.T("Names and jargon the speech service should expect and the language model should keep as written."),
		i18n.T("Open Dictionary"), "/dictionary")
	sectionTitle(i18n.T("Your shortcuts"))
	ui.Column().Key("ob-keys").Style(s.Gap(px(t, sp1))).Children(func() {
		row := func(title, keys string) {
			ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.Grow(1), s.MinWidth(0))
				if keys == "" {
					keys = i18n.T("None")
				}
				ui.Text(keys).Style(s.FontSize(px(t, fsCaption)), s.Font("monospace"), s.TextColor(uiTok.Text2))
			})
		}
		for _, f := range hotkey.Features {
			row(uitext.FeatureTitle(f), a.featureKeys(f))
		}
		row(uitext.FeatureTitle(hotkey.PasteLast), uitext.HotkeyText(a.prefs.Features.PasteLast.Keys))
	})
}
