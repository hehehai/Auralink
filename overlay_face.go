package main

// The overlay's face (overlay.go): its view, the pill's material and row,
// the live line, the group's name, the working and notice texts and the
// features' icons.

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/overlay/layout"
	"github.com/hehehai/Auralink/internal/session"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// overlayView is the overlay window's content.
func (a *app) overlayView() {
	c := ui.Current()
	a.ensureOverlaySigs()
	c.SetTheme(overlayTheme())
	c.Root().Style(style.Background(style.Transparent))
	if !a.overlayMotion() {
		c.DisableAnimations()
	}

	var elapsed time.Duration
	ui.OnFrame(func(f ui.Frame) bool {
		if a.ov.reveal {
			// This frame draws the new face: opaque from the next one.
			a.ov.reveal = false
			a.post(a.revealOverlay)
		}
		motion := a.overlayMotion()
		var step time.Duration
		switch {
		case motion && (a.ov.mode == ovRecording || a.ov.mode == ovWorking || a.ov.mode == ovAnswer && (a.cardRecording() || a.cardNow().spinning())):
			step = layout.Tick
		case a.ov.mode == ovRecording && a.prefs.Overlay.ShowTime:
			step = 250 * time.Millisecond
		default:
			elapsed = 0
			return true
		}
		elapsed += f.Delta
		if elapsed >= step {
			elapsed = 0
			a.ov.tick.Set(a.ov.tick.Peek() + 1)
		}
		return true
	})

	ui.Dynamic(func() {
		a.ov.rev.Get()
		if a.ov.mode != ovAnswer {
			// The pill moves with the clock: it is built again on each
			// tick (the pointer goes through it, nothing to keep). The
			// card keeps its buttons, its scroll and its selection: only
			// its waveform and spinner follow the clock (cardHeader).
			a.ov.tick.Get()
		}
		a.overlayMeasure()
		motion := a.overlayMotion()
		look := pillLook{time: a.prefs.Overlay.ShowTime, motion: motion, phase: a.overlayPhase(), w: a.ov.w}
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(layout.Pad)).Children(func() {
			o := a.prefs.Overlay
			switch a.ov.mode {
			case ovAnswer:
				// Voxt's card does not move (isMovableByWindowBackground off):
				// its text is selectable.
				faceStyle(ui.Column().Key("ov-face"), o, ovAnswer, a.ov.h).Children(func() { a.overlayCard() })
			case ovNotice:
				a.overlayNotice()
			default:
				// The pointer goes through it (passThrough): nothing to drag.
				faceStyle(ui.Column().Key("ov-face"), o, a.ov.mode, a.ov.h).Children(func() {
					overlayPill(a.pillSession(), a.ov.mode, look) // mute_link.go: the output's note
				})
			}
		})
	})
}

// Colours of the face; the live text's is Voxt's: white, 85 %.
var (
	ovText      = style.RGB(245, 245, 247)
	ovText2     = style.RGBA(235, 235, 245, 0.62)
	ovIcon      = style.RGBA(255, 255, 255, 0.92)
	ovLiveColor = style.RGBA(255, 255, 255, ovLiveAlpha)
)

const ovLiveAlpha = 0.85

// faceRadius is the face's corner radius in mode, h DIPs high: the
// setting's, at most a capsule for the pill.
func faceRadius(o settings.Overlay, mode overlayMode, h int) float32 {
	radius := float32(o.Radius)
	if mode != ovAnswer {
		radius = min(radius, float32(h)/2)
	}
	return radius
}

// faceStyle gives e, the face, its look in mode, h DIPs high: the radius,
// the translucent fill, the hairline and the shadow. Give it children.
func faceStyle(e ui.Element, o settings.Overlay, mode overlayMode, h int) ui.Element {
	return e.Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Radius(faceRadius(o, mode, h)),
		style.Background(style.RGBA(22, 22, 26, layout.FaceAlpha(o))),
		style.BorderWidth(1),
		style.BorderColor(style.RGBA(255, 255, 255, 0.12)),
		style.Shadow(style.BoxShadow{X: 0, Y: layout.ShadowY, Blur: layout.ShadowBlur, Spread: 0, Color: style.RGBA(0, 0, 0, layout.ShadowA)}),
	)
}

// pillLook is how the pill draws: with the time, moving, at phase
// seconds, w DIPs wide.
type pillLook struct {
	time   bool
	motion bool
	phase  float64
	w      int
}

// overlayPill is the recording and working pill of s in mode, look.w
// wide: the feature's icon, the waveform or the loader, the time and the
// matched group when they show, in a row centred in the pill (Voxt's
// compact card); with live text the row and the text's line under it,
// both centred, in the wider padding of Voxt's card with text.
func overlayPill(s session.Snapshot, mode overlayMode, look pillLook) {
	text := liveLineText(s)
	// The face's border takes layout.Border of its padding (MyGo's border box).
	attrs := []style.Attr{
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Padding(layout.PillPadY-layout.Border, layout.PillPadX-layout.Border),
	}
	if text != "" {
		attrs = append(attrs,
			style.Padding(layout.LivePadY-layout.Border, layout.LivePadX-layout.Border),
			style.Gap(layout.LiveGap),
		)
	}
	col := ui.Column().Style(attrs...)
	col.Children(func() {
		ui.Row().Style(style.Height(layout.RowH), style.NoShrink(true), style.Gap(layout.Gap), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(layout.IconSlot), style.Height(layout.RowH), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				ui.Icon(overlayKindIcon(s.Kind).Bold).Style(style.Width(layout.IconSize), style.Height(layout.IconSize), style.TextColor(ovIcon), style.NoShrink(true)).Label(uitext.KindTitle(s.Kind))
			})
			if mode == ovRecording {
				waveform(s.Levels, !s.HeardAt.IsZero(), look)
				if look.time {
					ui.Box().Style(style.Width(layout.TimeW), style.Height(layout.RowH), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Text(clock(s.Elapsed(time.Now()))).Style(style.FontSize(12), style.Font("monospace"), style.TextColor(ovText2), style.SingleLine(true), style.NoShrink(true))
					})
				}
			} else {
				overlayLoader(uitext.WorkingText(s), look)
			}
			if name := uitext.SceneShort(s); name != "" {
				ui.Text(name).Style(style.FontSize(layout.SceneSize), style.TextColor(ovText2), style.SingleLine(true), style.Ellipsis("…"), style.MaxWidth(layout.SceneMaxW), style.MinWidth(0), style.Shrink(1)).
					Label(i18n.T("App enhancement: %s", uitext.SceneLabel(s)))
			}
		})
		if text != "" {
			liveLine(text, float32(max(look.w, layout.PillW)-2*layout.LivePadX), look.motion)
		}
	})
}

// liveLineText is the live text as its line shows it: its spaces and
// line breaks one space each.
func liveLineText(s session.Snapshot) string {
	return strings.Join(strings.Fields(liveText(s)), " ")
}

// liveLine is the live text on one line, width DIPs wide: centred while
// it fits, else scrolled so that its newest words show at the right
// edge, the letters at the left edge fading out to say that more came before.
func liveLine(text string, width float32, motion bool) {
	measure := func(t string) float32 {
		return ui.ShapeRichText([]ui.Span{liveTextKey(t).span()}, style.Attr{}, 0).Width
	}
	box := ui.Row().Key("ov-live").Style(style.Width(width), style.Height(layout.LineH), style.NoShrink(true), style.Align(style.Center), style.Overflow(style.Clip)).Label(text)
	// Centred under the row while it fits; else its end at the right edge.
	target := width - measure(text)
	if target > 0 {
		target /= 2
	}
	x := target
	shown, at, spans := text, x, []ui.Span{{Text: text, Style: style.Of(style.FontSize(layout.LiveSize), style.FontWeight(style.Weight(layout.LiveWeight)), style.TextColor(ovLiveColor))}}
	if x < 0 {
		shown, at, spans = fadeSpans(text, -x, measure)
		at = x + at
	}
	box.Children(func() {
		ui.Spans(spans).Style(style.NoWrap(true), style.NoShrink(true), style.FixedLineHeight(layout.LineH), style.X(at)).Label(shown)
	})
}

// fadeSpans are the part of text that shows when it is scrolled off DIPs
// to the left, measure telling how wide a part of it is: the letters past
// the edge, where the shown part starts (from the text's start), and its
// spans: the letters in the layout.FadeW after the edge fading in from it, the
// rest as ovText.
func fadeSpans(text string, off float32, measure func(string) float32) (string, float32, []ui.Span) {
	r := []rune(text)
	// The first letter that ends past the edge.
	lo, hi := 0, len(r)
	for lo < hi {
		mid := (lo + hi) / 2
		if measure(string(r[:mid+1])) <= off {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	from := measure(string(r[:lo]))
	var spans []ui.Span
	i, start := lo, from-off
	for ; i < len(r) && start < layout.FadeW; i++ {
		end := measure(string(r[:i+1])) - off
		mid := max(0, (start+end)/2)
		a := min(mid/layout.FadeW, 1)
		spans = append(spans, ui.Span{Text: string(r[i]), Style: style.Of(style.FontSize(layout.LiveSize), style.FontWeight(style.Weight(layout.LiveWeight)), style.TextColor(style.RGBA(255, 255, 255, ovLiveAlpha*(0.1+0.9*a))))})
		start = end
	}
	if i < len(r) {
		spans = append(spans, ui.Span{Text: string(r[i:]), Style: style.Of(style.FontSize(layout.LiveSize), style.FontWeight(style.Weight(layout.LiveWeight)), style.TextColor(ovLiveColor))})
	}
	return string(r[lo:]), from, spans
}

// liveText is the text the pill shows under it, the same in every flow
// (10-15, third round): the answer as the model writes it; until then
// what it works on: what the speech service heard so far (a file
// service's whole text, while it is cleaned up), else the selection it
// translates.
func liveText(s session.Snapshot) string {
	working := s.State == session.Composing || s.State == session.Delivering
	if d := strings.TrimSpace(s.Draft); d != "" && working {
		return d
	}
	if p := strings.TrimSpace(s.Partial); p != "" || !working {
		return p
	}
	return strings.TrimSpace(s.Selection)
}

// overlayKindIcon is a feature's icon in the overlay: Voxt's mode icons
// (10-15: the overlay's icons are Voxt's, the app's pages keep Solar's).
func overlayKindIcon(k store.Kind) icons.Icon {
	switch k {
	case store.KindTranslate:
		return icons.VoxtTranslate
	case store.KindRewrite:
		return icons.VoxtRewrite
	}
	return icons.VoxtTranscribe
}

// kindIcon is a feature's icon; uitext.KindTitle its name.
func kindIcon(k store.Kind) icons.Icon {
	switch k {
	case store.KindTranslate:
		return translateIcon
	case store.KindRewrite:
		return rewriteIcon
	}
	return transcribeIcon
}

// overlayNotice is a notice: the pill with an icon and one line in place
// of the waveform; with an action, a click on it runs the action.
func (a *app) overlayNotice() {

	t := viewTheme()
	n := a.notice
	if n == nil {
		return
	}
	label := noticeActionLabel(n.action)
	content := func() {
		// Centred, as the pill's row: a notice narrower than layout.NoticeW
		// keeps its sides even. The border takes layout.Border of the padding.
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(0, layout.PillPadX-layout.Border), style.Gap(layout.Gap), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ic, col := icons.DangerCircle, tok(t).Danger
			if n.warn {
				ic, col = icons.DangerTriangle, tok(t).Warning
			}
			ui.Box().Style(style.Width(layout.IconSlot), style.Height(layout.RowH), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				ui.Icon(ic.Bold).Style(style.Width(layout.IconSize), style.Height(layout.IconSize), style.TextColor(col), style.NoShrink(true))
			})
			ui.Text(n.text).Style(style.FontSize(layout.NoticeSize), style.TextColor(ovText), style.SingleLine(true), style.Ellipsis("…"), style.Shrink(1), style.MinWidth(0))
			if label != "" {
				ui.Icon(icons.AltArrowRight.Linear).Style(style.Width(14), style.Height(14), style.TextColor(ovText2), style.NoShrink(true), style.Margin(0, 0, 0, -2))
			}
		})
	}
	o := a.prefs.Overlay
	if label == "" {
		faceStyle(ui.Column().Key("ov-face"), o, ovNotice, a.ov.h).DragWindow().Label(n.text).Children(content)
		return
	}
	b := faceStyle(ui.ButtonBase().Key("ov-notice"), o, ovNotice, a.ov.h).Style(
		style.Hover(style.Background(style.RGBA(34, 34, 40, min(layout.FaceAlpha(o)+0.06, 1)))),
	).Label(n.text + " · " + label)
	b.Children(content).OnClick(func() {
		a.noticeAction(n.action)
	})
}
