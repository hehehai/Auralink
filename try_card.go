package main

// The Try area: a session started from a page (a feature page, Home, the
// setup guide) whose result stays on it instead of going to the app in
// front, with its recording, its notice and its result's timings.

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/hotkey"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/session"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// ---- Try it ----

// trySessionOf reports whether the current session is a try of feature.
func (a *app) trySessionOf(feature string) bool {
	s := a.sess
	return s.ID != "" && s.Try && s.Kind == featureKind(feature)
}

// tryIntro is what a feature's Try area says before a try: its shortcut
// (pressed while Auralink is in front, it starts a try here) or Start.
func (a *app) tryIntro(feature string) string {
	keys := a.featureKeys(feature)
	switch feature {
	case hotkey.Translate:
		if keys != "" {
			return i18n.T("Press %s or Start and say a sentence or two: the translation shows here and is not typed anywhere.", keys)
		}
		return i18n.T("Say a sentence or two: the translation shows here and is not typed anywhere.")
	case hotkey.Rewrite:
		if keys != "" {
			return i18n.T("Press %s or Start and say what to write (\"a short note saying I will be late\"): the answer shows here and is not typed anywhere.", keys)
		}
		return i18n.T("Say what to write (\"a short note saying I will be late\"): the answer shows here and is not typed anywhere.")
	}
	if keys != "" {
		return i18n.T("Press %s or Start and say a sentence or two: the result shows here and is not typed anywhere.", keys)
	}
	return i18n.T("Say a sentence or two: the result shows here and is not typed anywhere.")
}

func (a *app) featureTry(feature string) {
	u := a.fui(feature)
	sectionTitle(i18n.T("Try it"))
	ui.Dynamic(func() {
		a.rev.Get()
		a.tryCard(tryOpts{
			prefix: uitext.FeaturePrefix(feature), feature: feature, mine: a.trySessionOf(feature),
			intro: a.tryIntro(feature), block: &u.block,
			start: func() *sessionNotice { _, n := a.startTry(featureKind(feature)); return n },
		})
	})
}

// tryOpts describe a Try card: a feature page's, Home's, a step of the
// setup guide's.
type tryOpts struct {
	prefix  string // keys its controls
	feature string // what Start tries
	// mine: the current session is this card's try (its id, for the
	// setup guide: a late or another place's session never shows).
	mine  bool
	intro string // before a try
	// block is why Start (or the shortcut) did not start, nil for
	// nothing; start starts a try and says why not.
	block **sessionNotice
	start func() *sessionNotice
}

// tryCard is a Try area: Start, the try while it records and works, its
// result, why it did not start.
func (a *app) tryCard(o tryOpts) {
	c := ui.Current()
	t := c.Theme()
	p := o.prefix
	s := a.sess
	try := o.mine
	clear := func() {
		*o.block = nil
		a.bump()
	}
	card().Key(p + "-try").Children(func() {
		switch {
		case try && s.State == session.Recording:
			a.tryRecording(p, s)
			return
		case try && s.State.Live():
			ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
				ui.Spinner().Style(style.Width(px(t, 16)), style.Height(px(t, 16)))
				ui.Text(uitext.WorkingText(s)).Style(style.Grow(1), style.MinWidth(0))
				ghostButton(i18n.T("Cancel")).Key(p + "-try-cancel").OnClick(func() {
					a.cancelSession()
				})
			})
			if d := strings.TrimSpace(s.Draft); d != "" && s.State == session.Composing {
				fillCard().Key(p + "-try-draft").Style(style.Padding(px(t, sp3))).Children(func() {
					ui.Text(d).Selectable()
				})
			}
			return
		}
		if try && s.State.Ended() {
			a.tryEnded(p, s, clear)
		} else if o.intro != "" {
			caption(o.intro)
		}
		if n := *o.block; n != nil {
			notice(p+"-try-block", noticeError, n.text, n.more, a.noticeButton(p+"-try-block-action", n.action, clear), clear)
		}
		ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.Wrap(true)).Children(func() {
			label := i18n.T("Start")
			if try && s.State.Ended() {
				label = i18n.T("Try again")
			}
			busy := s.State.Live()
			recordButton(label).Key(p + "-try-start").Label(i18n.T("Start a try")).Disabled(busy).OnClick(func() {
				*o.block = o.start()
				a.bump()
			})
			if busy {
				if s.Kind == store.KindTranscribe {
					caption(i18n.T("A transcription is running."))
				} else {
					caption(i18n.T("Another session is running."))
				}
			}
		})
	})
}

// noticeButton is a notice's action button, nil for none; clear hides
// the notice.
func (a *app) noticeButton(key, action string, clear func()) func() {
	label := noticeActionLabel(action)
	if label == "" {
		return nil
	}
	return func() {
		ui.Button(label).Key(key).OnClick(func() {
			clear()
			a.noticeAction(action)
		})
	}
}

// tryRecording is the Try area while it records: the levels, the time,
// the live text, Stop and Cancel.
func (a *app) tryRecording(p string, s session.Snapshot) {

	t := viewTheme()
	// The levels, the clock and the live text follow a.live; the card
	// around them, Stop and Cancel stay built while it records.
	ui.Row().Style(style.Gap(px(t, sp3)), style.Align(style.Center)).Children(func() {
		ui.Icon(kindIcon(s.Kind).Bold).Style(style.Width(px(t, 18)), style.Height(px(t, 18)), style.TextColor(uiTok.Record), style.NoShrink(true))
		ui.Dynamic(func() {
			a.live.Get()
			levelBars(a.sess.Levels, !a.sess.HeardAt.IsZero())
		})
		ui.Text(func() string { a.live.Get(); return clock(a.sess.Elapsed(time.Now())) }).Style(style.FontSize(px(t, fsCaption)), style.Font("monospace"), style.TextColor(uiTok.Text2), style.NoShrink(true))
	})
	ui.Dynamic(func() {
		a.live.Get()
		live := strings.TrimSpace(a.sess.Partial)
		if live == "" {
			caption(i18n.T("Listening…"))
		} else {
			ui.Text(live).Style(style.MaxLines(4), style.Ellipsis("…"))
		}
	})
	ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
		recordButton(i18n.T("Stop")).Key(p + "-try-stop").Label(i18n.T("Stop recording")).OnClick(func() {
			a.stopSession()
		})
		ghostButton(i18n.T("Cancel")).Key(p + "-try-cancel").OnClick(func() {
			a.cancelSession()
		})
	})
}

// levelBars draws the input levels as session.Bars bars, newest on the
// right, in the recording colour once the microphone is heard.
func levelBars(levels []float64, heard bool) {

	t := viewTheme()
	ui.Row().Key("tr-wave").Style(style.Grow(1), style.MinWidth(0), style.Height(px(t, 24)), style.Gap(px(t, 3)), style.Align(style.Center)).Label(i18n.T("Input level")).Children(func() {
		pad := session.Bars - len(levels)
		col := uiTok.Record
		if !heard {
			col = uiTok.G[5]
		}
		for i := range session.Bars {
			v := 0.0
			if i >= pad {
				v = levels[i-pad]
			}
			ui.Box().Style(style.Width(px(t, 3)), style.Height(px(t, float32(3+min(max(v, 0), 1)*21))), style.Radius(px(t, 1.5)), style.Background(col))
		}
	})
}

// tryEnded is a finished try: its result (or why there is none), what
// was recognised, the stage times and Copy.
func (a *app) tryEnded(p string, s session.Snapshot, clear func()) {
	c := ui.Current()
	t := viewTheme()
	switch s.State {
	case session.Cancelled:
		caption(i18n.T("Cancelled."))
		return
	case session.Failed:
		if s.Problem != nil {
			text, more, action := sessionProblemText(s.Problem)
			if text != "" {
				btn := a.noticeButton(p+"-try-failed-action", action, clear)
				f := failure{key: s.ID, title: i18n.T("The try failed"), code: codeTry, kind: "session_" + s.Problem.Code,
					where: tryWhere(p, s.Kind), message: errText(s.Problem.Err)}
				notice(p+"-try-failed", noticeError, text, more, func() {
					a.reportLink(f)
					if btn != nil {
						btn()
					}
				}, nil)
				return
			}
		}
		caption(i18n.T("Nothing was heard."))
		return
	}
	if pr := s.Problem; pr != nil {
		if text, more, action := sessionProblemText(pr); text != "" {
			notice(p+"-try-warn", noticeWarn, text, more, a.noticeButton(p+"-try-warn-action", action, clear), nil)
		}
	}
	ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
		ui.Text(i18n.T("Result")).Style(style.FontSize(px(t, fsCaption)), style.FontWeight(600), style.TextColor(uiTok.Text2), style.Grow(1))
		ghostIconButton(icons.Copy, i18n.T("Copy")).Key(p + "-try-copy").Label(i18n.T("Copy the result")).Disabled(s.Result == "").OnClick(func() {
			c.WriteClipboard(s.Result)
			a.toast(i18n.T("Copied"))
		})
	})
	fillCard().Key(p + "-try-result").Style(style.Padding(px(t, sp3))).Children(func() {
		ui.Text(s.Result).Selectable()
	})
	if raw := strings.TrimSpace(s.Raw); raw != "" && raw != strings.TrimSpace(s.Result) {
		title := i18n.T("As recognised")
		if s.Kind == store.KindRewrite {
			title = i18n.T("Your instruction")
		}
		ui.Column().Style(style.Gap(px(t, 4))).Children(func() {
			ui.Text(title).Style(style.FontSize(px(t, fsCaption)), style.FontWeight(600), style.TextColor(uiTok.Text2))
			ui.Text(raw).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2)).Selectable()
		})
	}
	if line := uitext.TimingsText(s); line != "" {
		caption(line)
	}
}

// tryWhere is where a Try card is, for its failure's report: Home, the
// setup guide or a feature's page.
func tryWhere(prefix string, kind store.Kind) string {
	page := map[store.Kind]string{store.KindTranslate: "Translate", store.KindRewrite: "Rewrite"}[kind]
	if page == "" {
		page = "Transcribe"
	}
	switch {
	case prefix == "home":
		return "Home › Try"
	case strings.HasPrefix(prefix, "ob-"):
		return "Setup guide › " + page + " › Try"
	}
	return page + " › Try"
}
