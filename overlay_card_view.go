package main

// The answer card's view (overlay_card.go): its header with the actions,
// the language capsule, the waveform of a follow-up, the text or a
// conversation's bubbles, and the line under them.

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/overlay/layout"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// overlayCard is the answer card's content, in the face.
func (a *app) overlayCard() {

	v := a.cardNow()
	msgH := 0
	if v.msg != "" {
		msgH = layout.CardMsgGap + layout.CardMsgH
	}
	bodyH := float32(max(a.ov.h-layout.CardChrome-msgH, 0))
	// The border takes layout.Border of the padding (MyGo's border box).
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(layout.CardPadTop-layout.Border, layout.CardPadX-layout.Border, layout.CardPadY-layout.Border, layout.CardPadX-layout.Border),
	).Children(func() {
		ui.Row().Style(s.Height(layout.CardHeadH), s.NoShrink(true), s.Gap(layout.CardHeadGap), s.Align(s.Center)).Children(func() {
			a.cardHeader(v)
		})
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.Margin(layout.CardRuleTop, 0, 0, 0), s.Background(ovCardRule))
		a.cardBody(v, bodyH)
		if v.msg != "" {
			ui.Row().Style(s.Height(layout.CardMsgH), s.NoShrink(true), s.Margin(layout.CardMsgGap, 0, 0, 0), s.Gap(6), s.Align(s.Center)).Label(v.msg).Children(func() {
				ic, col := icons.InfoCircle, ovText2
				if v.failed != nil {
					ic, col = icons.DangerCircle, tok(viewTheme()).Danger
				}
				ui.Icon(ic.Linear).Style(s.Width(12), s.Height(12), s.TextColor(col), s.NoShrink(true))
				ui.Text(v.msg).Style(s.FontSize(12), s.TextColor(ovText2), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1)).Tooltip(v.msg)
			})
		}
	})
}

// cardHeader is the card's header: what it is, then what it offers.
func (a *app) cardHeader(v cardView) {
	// Voxt's: one answer icon for every single result, the microphone over
	// a conversation (its waveform beside it).
	c := ui.Current()
	ic := icons.VoxtAnswer
	if v.conversation {
		ic = icons.VoxtTranscribe
	}
	ui.Icon(ic.Bold).Style(s.Width(layout.CardIcon), s.Height(layout.CardIcon), s.TextColor(s.RGB(255, 255, 255)), s.Opacity(ovCardIconA(v)), s.NoShrink(true)).Label(uitext.KindTitle(v.kind))
	if v.conversation {
		// Voxt's: a small waveform in the title's place, moving while a
		// follow-up records.
		ui.Dynamic(func() {
			a.ov.tick.Get()
			cardWave(v, a.overlayMotion(), a.overlayPhase())
		})
		ui.Spacer()
	} else {
		ui.Text(v.title).Style(s.FontSize(layout.CardTitleSize), s.FontWeight(600), s.TextColor(s.RGB(255, 255, 255)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
		if v.busy {
			// Voxt's spinner: an arc turning once in 0.9 s, 88 %.
			ui.Icon(icons.VoxtSpinner.Linear).Style(
				s.Width(12),
				s.Height(12),
				s.TextColor(s.RGBA(255, 255, 255, 0.88)),
				s.NoShrink(true),
				s.Rotate(func() float32 { a.ov.tick.Get(); return float32(math.Mod(a.overlayPhase()*400, 360)) }),
			).Label(i18n.T("Translating…"))
		}
		ui.Box().Style(s.Grow(1), s.MinWidth(0)) // Voxt's Spacer(minLength: 12): the gap
	}
	if v.kind == store.KindTranslate && v.failed == nil {
		a.cardLanguage(v)
	}
	switch {
	case v.canStop:
		cardCapsule("ov-card-stop", i18n.T("Done"), i18n.T("Stop recording the follow-up"), func() {
			a.closeLangMenu()
			a.stopSession()
		})
	case v.canFollowUp:
		tip := i18n.T("Follow up by voice")
		if v.follow != "" {
			tip = i18n.T("Follow up by voice (%s)", v.follow)
		}
		cardCapsule("ov-card-continue", i18n.T("Continue"), tip, func() {
			a.closeLangMenu()
			a.followUpAnswer("")
		})
	case v.canRetry:
		cardCapsule("ov-card-retry", i18n.T("Try again"), "", func() {
			a.closeLangMenu()
			a.retryAnswer("")
		})
	}
	if v.failed == nil {
		tip := i18n.T("Insert into %s", cmpOr(v.target, i18n.T("the app")))
		if v.why != "" {
			tip = v.why
		}
		cardIconButton("ov-card-insert", i18n.T("Insert"), tip, icons.Pen, v.canInsert, func() {
			a.closeLangMenu()
			a.insertAnswer()
		})
		copyIcon, copyLabel := icons.Copy, i18n.T("Copy")
		if v.copied {
			copyIcon, copyLabel = icons.CopyCheck, i18n.T("Copied")
		}
		cardIconButton("ov-card-copy", copyLabel, copyLabel, copyIcon, v.canCopy, func() {
			a.closeLangMenu()
			a.copyAnswer(c.WriteClipboard)
		})
	}
	cardIconButton("ov-card-close", i18n.T("Close"), "", icons.Close, true, func() {
		a.closeAnswer()
	})
}

// ovCardIconA is how opaque the card's icon is: Voxt's microphone over a
// conversation at 92 %, its answer icon whole (its bubble is dim itself).
func ovCardIconA(v cardView) float32 {
	if v.conversation {
		return 0.92
	}
	return 1
}

// cardSpinning says whether the card shows a spinner (it turns).
func (v cardView) spinning() bool { return !v.conversation && v.busy }

// cardIconButton is one of the header's round buttons (Voxt's
// AnswerHeaderActionButton): 24, white 8 % (16 % and a hairline under
// the pointer); dim when it cannot.
func cardIconButton(key, label, tip string, icon icons.Icon, enabled bool, onClick func()) {
	bg := s.RGBA(255, 255, 255, 0.08)
	if !enabled {
		bg = s.RGBA(255, 255, 255, 0.04)
	}
	attrs := []s.Attr{
		s.Width(layout.CardBtn),
		s.Height(layout.CardBtn),
		s.Radius(layout.CardBtn / 2),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(s.RGBA(255, 255, 255, 0)),
	}
	if enabled {
		attrs = append(attrs, s.Hover(s.Background(s.RGBA(255, 255, 255, 0.16)), s.BorderColor(s.RGBA(255, 255, 255, 0.18))))
	}
	b := ui.ButtonBase().Key(key).Style(attrs...).Label(label).Disabled(!enabled)
	if tip != "" {
		b.Tooltip(tip)
	}
	alpha := float32(0.92)
	if !enabled {
		alpha = 0.42 * 0.92
	}
	b.Children(func() {
		ui.Icon(icon.Linear).Style(s.Width(layout.CardBtnIcon), s.Height(layout.CardBtnIcon), s.TextColor(s.RGBA(255, 255, 255, alpha)))
	}).OnClick(onClick)
}

// cardCapsule is the header's text button (Voxt's AnswerContinueButton):
// 24 high, 11 semibold.
func cardCapsule(key, label, tip string, onClick func()) {
	b := ui.ButtonBase().Key(key).Style(
		s.Height(layout.CardBtn),
		s.Padding(0, 10-layout.Border),
		s.Radius(layout.CardBtn/2),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Background(s.RGBA(255, 255, 255, 0.08)),
		s.BorderWidth(1),
		s.BorderColor(s.RGBA(255, 255, 255, 0.1)),
		s.Hover(s.Background(s.RGBA(255, 255, 255, 0.16)), s.BorderColor(s.RGBA(255, 255, 255, 0.18))),
	).Label(label)
	if tip != "" {
		b.Tooltip(tip)
	}
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(600), s.TextColor(s.RGBA(255, 255, 255, 0.94)), s.SingleLine(true))
	}).OnClick(onClick)
}

// cardLanguage is Translate's target in the card (Voxt's capsule): its
// name and a chevron; a click opens our own menu of the languages
// (overlay_lang.go), where another translates the card's text again,
// into the card.
func (a *app) cardLanguage(v cardView) {

	open := a.answer.langOpen && v.canLang
	line, bg := s.RGBA(255, 255, 255, 0.12), s.RGBA(255, 255, 255, 0.08)
	if open {
		line, bg = tok(viewTheme()).Accent.Alpha(0.5), s.RGBA(255, 255, 255, 0.14)
	}
	attrs := []s.Attr{
		s.Height(layout.CardBtn),
		s.Padding(0, 10-layout.Border),
		s.Radius(layout.CardBtn / 2),
		s.NoShrink(true),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(line),
	}
	if v.canLang && !open {
		attrs = append(attrs, s.Hover(s.BorderColor(tok(viewTheme()).Accent.Alpha(0.28))))
	}
	b := ui.ButtonBase().Key("ov-card-lang").Style(attrs...).
		Label(i18n.T("Translate into")).Disabled(!v.canLang).Checked(open)
	alpha := float32(1)
	if !v.canLang && !v.busy {
		alpha = 0.6
	}
	chevron := icons.AltArrowDown
	if open && a.prefs.Overlay.Position != "top" {
		chevron = icons.AltArrowUp // it opens upward
	}
	b.Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(uitext.TargetLanguageLabel(v.lang)).Style(s.FontSize(11), s.FontWeight(600), s.TextColor(s.RGBA(255, 255, 255, 0.92*alpha)), s.SingleLine(true), s.Ellipsis("…"), s.MaxWidth(layout.CardLangMaxW), s.MinWidth(0))
			ui.Icon(chevron.Bold).Style(s.Width(10), s.Height(10), s.TextColor(s.RGBA(255, 255, 255, 0.72*alpha)), s.NoShrink(true))
		})
	}).OnClick(func() {
		a.toggleLangMenu()
	})
}

// cardWave is a conversation's waveform (Voxt's AnswerConversationWaveView:
// its 16 bars at 0.84 × 0.82), 96 wide: the levels while a follow-up
// records, a quiet pattern otherwise.
func cardWave(v cardView, motion bool, phase float64) {
	const sx, sy = 0.84, 0.82
	bars := layout.WaveBars(v.levels)
	quiet := [...]float32{3.2, 3.9, 4.6, 5.1, 4.2, 3.5, 4.4, 4.9}
	label := i18n.T("Input level")
	ui.Row().Key("ov-card-wave").Style(s.Width(layout.CardWaveW), s.Height(layout.CardIcon), s.NoShrink(true), s.Gap(layout.WaveBarGap*sx), s.Align(s.Center)).Label(label).Children(func() {
		for i, lv := range bars {
			h := quiet[i%len(quiet)] * sy
			if v.recording && v.heard {
				h = (layout.WaveBarMinH + (layout.WaveBarMaxH-layout.WaveBarMinH)*float32(lv)) * sy
				if motion {
					h += float32(layout.WaveIdle(i, lv, phase)) * sy
				}
			}
			ui.Box().Style(s.Width(layout.WaveBarW*sx), s.Height(h), s.Radius(layout.WaveBarR), ui.GradientFill(ui.LinearGradient{From: s.RGBA(255, 255, 255, 0.98), To: s.RGBA(255, 255, 255, 0.8), Angle: 180}), s.NoShrink(true))
		}
	})
}

// cardBody is the card's text, bodyH high: it scrolls past that. A
// conversation follows its newest turn while it shows the end.
func (a *app) cardBody(v cardView, bodyH float32) {
	a.ensureOverlaySigs()
	st := a.ov.cardScroll
	key := a.answer.id + "/" + a.sess.ID
	if v.conversation {
		key = a.answer.id + "/conversation"
	}
	if key != a.ov.cardScrollKey {
		a.ov.cardScrollKey = key
		if v.conversation {
			st.ScrollTo(0, math.MaxFloat32)
		} else {
			st.ScrollTo(0, 0)
		}
	} else if v.conversation && st.Y() >= st.MaxY()-2 {
		st.ScrollTo(0, math.MaxFloat32)
	}
	ui.ScrollView().Key("ov-card-body").Style(s.Height(bodyH), s.NoShrink(true), s.Margin(layout.CardRuleGap, 0, 0, 0)).TrackScroll(st).Children(func() {
		ui.Column().Style(s.Padding(0, layout.CardInset, 0, 0)).Children(func() {
			for i, b := range cardBlocks(v) {
				a.cardBlockView(i, b)
			}
		})
	})
}

// cardBlockView draws one piece of the card's text.
func (a *app) cardBlockView(idx int, b cardBlock) {

	switch {
	case b.bubble:
		a.cardBubbleView(idx, b)
	case b.problem:
		ui.Row().Key(idx).Style(s.Gap(layout.ProblemGap), s.Align(s.Start), s.Margin(b.gap, 0, 0, 0)).Children(func() {
			ui.Icon(icons.DangerCircle.Bold).Style(s.Width(layout.ProblemIcon), s.Height(layout.ProblemIcon), s.TextColor(tok(viewTheme()).Danger), s.NoShrink(true))
			ui.Text(b.text.text).Style(s.FontSize(b.text.size), s.FontWeight(s.Weight(b.text.weight)), s.TextColor(b.color), s.Grow(1), s.MinWidth(0))
		})
	default:
		attrs := []s.Attr{s.FontSize(b.text.size), s.TextColor(b.color), s.Margin(b.gap, 0, 0, 0)}
		if b.text.weight != 0 {
			attrs = append(attrs, s.FontWeight(s.Weight(b.text.weight)))
		}
		t := ui.Text(b.text.text).Key(idx).Style(attrs...)
		if b.selectable {
			t.Selectable()
		}
	}
}

// cardBubbleView is a conversation's turn (Voxt's
// RewriteConversationBubble): 340 wide, the user's on the right; an
// answer shows Copy under the pointer.
func (a *app) cardBubbleView(idx int, b cardBlock) {
	c := ui.Current()
	justify := s.Start
	bg, line := s.RGBA(255, 255, 255, 0.06), s.RGBA(255, 255, 255, 0.08)
	titleA, textA := float32(0.64), float32(0.92)
	if b.user {
		justify, bg, line, titleA = s.End, s.RGBA(255, 255, 255, 0.1), s.RGBA(255, 255, 255, 0.12), 0.7
	}
	if b.live {
		textA = 0.84
		if !b.user {
			titleA = 0.54
		}
	}
	hovered := ui.NewSignal(false)
	ui.Row().Key(idx).Style(s.Justify(justify), s.Margin(b.gap, 0, 0, 0)).Children(func() {
		colAttrs := []s.Attr{
			s.Width(layout.BubbleW),
			s.NoShrink(true),
			s.Padding(layout.BubblePadY-layout.Border, layout.BubblePadX-layout.Border),
			s.Gap(layout.BubbleTitleGap),
			s.Radius(layout.BubbleRadius),
			s.Background(bg),
			s.BorderWidth(1),
			s.BorderColor(line),
		}
		if b.user {
			colAttrs = append(colAttrs, s.Align(s.End))
		}
		col := ui.Column().Key("bubble").Style(colAttrs...)
		if !b.user && !b.live {
			col.OnHover(func(in bool) { hovered.Set(in) })
		}
		col.Children(func() {
			if b.title.text != "" {
				ui.Text(b.title.text).Style(s.FontSize(layout.BubbleTitleSize), s.FontWeight(600), s.TextColor(s.RGBA(255, 255, 255, titleA)), s.SingleLine(true), s.Ellipsis("…"), s.MaxWidth(layout.BubbleW-2*layout.BubblePadX))
			}
			txtAttrs := []s.Attr{s.FontSize(layout.BubbleTextSize), s.FontWeight(500), s.TextColor(s.RGBA(255, 255, 255, textA))}
			if b.user {
				txtAttrs = append(txtAttrs, s.TextAlign(s.End))
			}
			t := ui.Text(b.text.text).Style(txtAttrs...)
			if !b.live {
				t.Selectable()
			}
			ui.Show(hovered, func() {
				copied := a.ov.bubbleCopied == b.text.text
				label, ic := i18n.T("Copy"), icons.Copy
				if copied {
					label, ic = i18n.T("Copied"), icons.CopyCheck
				}
				cb := ui.ButtonBase().Key("copy").Style(s.Position(s.Absolute), s.Top(8), s.Right(8), s.Height(22), s.Padding(0, 8-layout.Border), s.Radius(11), s.Background(s.RGBA(0, 0, 0, 0.74)), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.12))).Label(label)
				cb.Children(func() {
					ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Icon(ic.Linear).Style(s.Width(12), s.Height(12), s.TextColor(s.RGBA(255, 255, 255, 0.94)))
						ui.Text(label).Style(s.FontSize(10), s.FontWeight(600), s.TextColor(s.RGBA(255, 255, 255, 0.94)), s.SingleLine(true))
					})
				}).OnClick(func() {
					a.copyBubble(c.WriteClipboard, b)
				})
			})
		})
	})
}

// bubbleMark is how long a bubble's Copy shows its mark (Voxt's).
const bubbleMark = 1200 * time.Millisecond

// copyBubble copies an answer's bubble: its title, a blank line, its
// text (Voxt's).
func (a *app) copyBubble(copyText func(string), b cardBlock) {
	text := b.text.text
	if b.title.text != "" {
		text = b.title.text + "\n\n" + text
	}
	copyText(text)
	a.ov.bubbleCopied = b.text.text
	a.ov.bubbleSeq++
	seq := a.ov.bubbleSeq
	a.bumpOverlay()
	a.later(bubbleMark, func() {
		if a.ov.bubbleSeq == seq {
			a.ov.bubbleCopied = ""
			a.bumpOverlay()
		}
	})
}
