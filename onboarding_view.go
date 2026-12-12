package main

// The setup guide's dialog (onboarding.go): its frame, the steps' header,
// the title and the footer with Back and Continue.

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/session"
)

// ---- The view ----

// onboarding is the guide over the window: the steps as breadcrumbs over
// a thin ink progress line, a big title, one column, Back at the bottom
// left and Continue at the bottom right.
func (a *app) onboarding() {
	c := ui.Current()
	t := c.Theme()
	openSig := ui.NewSignal(a.ob.open)
	ui.Watch(a.rev.Get, func(_, _ int) {
		openSig.Set(a.ob.open)
	})
	ui.Watch(func() bool { return openSig.Get() }, func(on, _ bool) {
		if !on && a.ob.open {
			a.closeOnboarding()
		}
	})

	ui.DialogBase(openSig, func(backdrop, panel ui.Element) {
		var elapsed time.Duration
		ui.OnFrame(func(f ui.Frame) bool {
			if a.sess.Try && a.sess.State == session.Recording {
				elapsed += f.Delta
				if elapsed >= 250*time.Millisecond {
					elapsed = 0
					a.bumpLive() // the clock (tryRecording)
				}
			} else {
				elapsed = 0
			}
			return true
		})

		backdrop.Style(style.Background(style.RGBA(0, 0, 0, 0.35)))
		panel.Key("onboarding").Style(
			style.Dynamic(func() style.Attr {
				sz := c.Size().Get()
				dw, dh := onboardingDialogSize(t, sz.Width, sz.Height)
				return style.Of(style.Width(dw), style.Height(dh))
			}),
			style.Radius(px(t, radiusCard)),
			style.Background(uiTok.Bg),
			style.BorderWidth(1),
			style.BorderColor(uiTok.Line),
			style.Shadow(style.BoxShadow{X: 0, Y: 16, Blur: 40, Spread: 0, Color: style.RGBA(0, 0, 0, 0.3)}),
		).Label(i18n.T("Set up Auralink"))

		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Dynamic(func() {
				a.rev.Get()
				a.obHeader()
			})
			ui.ScrollView().Key("ob-scroll").Style(style.Grow(1), style.MinHeight(0)).Children(func() {
				ui.Dynamic(func() {
					a.rev.Get()
					ui.Column().Key("ob-step-"+itoa(a.ob.step)).Style(style.Padding(px(t, sp2), px(t, obPadX), px(t, sp5), px(t, obPadX)), style.Gap(px(t, sp3))).Children(func() {
						a.obTitle()
						switch a.ob.step {
						case obWelcome:
							a.obWelcomeStep()
						case obPermissions:
							a.permissionsSettings() // permissions.go
						case obServices:
							a.obServicesStep()
						case obTranscribe, obTranslate, obRewrite:
							a.obTryStep()
						default:
							a.obMoreStep()
						}
					})
				})
			})
			ui.Box().Style(style.Height(1), style.Background(uiTok.Line), style.NoShrink(true))
			ui.Dynamic(func() {
				a.rev.Get()
				a.obFooter()
			})
		})
	})
}

// The setup guide's size: smaller than the settings dialog, so the
// window shows around it. obMaxW × obMaxH at most, and at least a margin
// of 5% of the window's width (sp8 at the least) and 7.5% of its height
// (sp6 at the least): 600×440 in the 800×520 window, 600×374 in the
// smallest (680×440), where the settings dialog is 612×387. Its header,
// body and footer are obPadX in from its sides; the services step's
// cards are obCardMinW wide at least: two columns.
const (
	obMaxW     = 600
	obMaxH     = 440
	obPadX     = sp6
	obCardMinW = 240
)

func onboardingDialogSize(t *ui.Theme, w, h float32) (dw, dh float32) {
	mx := max(px(t, sp8), w*0.05)
	my := max(px(t, sp6), h*0.075)
	return min(w-2*mx, px(t, obMaxW)), min(h-2*my, px(t, obMaxH))
}

// obHeader is the steps as breadcrumbs (passed ones with a check), ×, and
// the progress line under them.
func (a *app) obHeader() {
	c := ui.Current()
	t := c.Theme()
	steps := obStepTitles()
	gap, arrow := a.obStepsSpacing(steps)
	ui.Row().Style(style.Padding(px(t, sp3), px(t, sp3), px(t, sp3), px(t, obPadX)), style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
		ui.Row().Style(style.GapX(gap), style.GapY(px(t, 2)), style.Align(style.Center), style.Grow(1), style.MinWidth(0), style.Wrap(true)).Children(func() {
			for i, label := range steps {
				if i > 0 {
					ui.Icon(icons.AltArrowRight.Linear).Style(style.Width(arrow), style.Height(arrow), style.TextColor(uiTok.Text3))
				}
				ui.Row().Key("ob-step-"+itoa(i)).Style(style.Gap(px(t, sp1)), style.Align(style.Center)).Children(func() {
					col := uiTok.Text3
					switch {
					case i == a.ob.step:
						col = uiTok.Text
					case a.ob.passed[i]:
						col = uiTok.Text2
						ui.Icon(icons.CheckCircle.Bold).Style(style.Width(px(t, 12)), style.Height(px(t, 12)), style.TextColor(uiTok.Accent))
					case i < a.ob.step:
						col = uiTok.Text2
					}
					attrs := []style.Attr{style.FontSize(px(t, fsCaption)), style.TextColor(col), style.SingleLine(true)}
					if i == a.ob.step {
						attrs = append(attrs, style.FontWeight(600))
					}
					ui.Text(label).Style(attrs...)
				})
			}
		})
		iconButton(icons.Close, i18n.T("Close the guide")).Key("ob-close").Tooltip(i18n.T("Close the guide (Settings → General opens it again)")).OnClick(func() {
			a.closeOnboarding()
		})
	})
	frac := float32(a.ob.step+1) / float32(obSteps)
	ui.Box().Style(style.Height(2)).Draw(func(p *ui.Painter, r ui.Rect) {
		k := tok(p.Theme())
		p.Fill(r, k.Line, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * frac, H: r.H}, k.Ink, 0)
	})
}

// obStepsSpacing is the breadcrumbs' gap and arrow size: 6 and 12, or
// 3 and 10 when those would wrap them (English with the try steps
// checked); they wrap only if even that is too wide.
func (a *app) obStepsSpacing(steps []string) (gap, arrow float32) {
	c := ui.Current()
	t := c.Theme()
	sz := c.Size().Get()
	dw, _ := onboardingDialogSize(t, sz.Width, sz.Height)
	room := dw - px(t, obPadX+sp3+sp2+28+2) // the header's padding, gap, × and rounding
	var need float32
	for i, s := range steps {
		var weight int
		if i == a.ob.step {
			weight = 600
		}
		tw := ui.ShapeRichText([]ui.Span{{Text: s, Style: style.Of(style.FontSize(px(t, fsCaption)), style.FontWeight(style.Weight(weight)))}}, style.Attr{}, 0).Width
		need += tw
		if a.ob.passed[i] && i != a.ob.step {
			need += px(t, 12+sp1) // the check
		}
	}
	gaps := float32(len(steps) - 1)
	if need+gaps*px(t, 12+2*6) <= room {
		return px(t, 6), px(t, 12)
	}
	return px(t, 3), px(t, 10)
}

// obTitle is the step's big title and its line of explanation.
func (a *app) obTitle() {

	t := viewTheme()
	var title, sub string
	switch a.ob.step {
	case obWelcome:
		title = i18n.T("Welcome to Auralink")
		sub = i18n.T("Speak in any app and get text where your cursor is: transcribe, translate and rewrite with the speech and language services you choose. A few short steps; you can skip any of them.")
	case obPermissions:
		title = i18n.T("Permissions")
	case obServices:
		title = i18n.T("Speech and language services")
		sub = i18n.T("Set up a speech service and a language model: paste a key, then test the connection. More are on the Model services page.")
	case obTranscribe:
		title = i18n.T("Try Transcribe")
		sub = i18n.T("Press the shortcut (or Start), read the sentence below or say anything, then press it again to stop. The result shows here.")
	case obTranslate:
		title = i18n.T("Try Translate")
		sub = i18n.T("Translate selected text, or what you say. Translate the sample below, or press the shortcut (or Start) and say a sentence.")
	case obRewrite:
		title = i18n.T("Try Rewrite")
		sub = i18n.T("With nothing selected, say what to write; with text selected, say how to change it. Press the shortcut (or Start) and ask for something short.")
	default:
		title = i18n.T("More to explore")
		sub = i18n.T("Auralink is ready. Two more things make it yours.")
	}
	ui.Column().Style(style.Gap(px(t, sp1)), style.Margin(px(t, sp3), 0, px(t, sp2), 0)).Children(func() {
		ui.Text(title).Style(style.FontSize(px(t, fsTitle)), style.FontWeight(600))
		if sub != "" {
			ui.Text(sub).Style(style.TextColor(uiTok.Text2))
		}
	})
}

// obFooter is Back, Skip and Continue (Start using Auralink on the last
// step). A try step's Continue waits for its try to pass; Skip moves on
// without it. Nothing moves while the step's try runs.
func (a *app) obFooter() {
	c := ui.Current()
	t := c.Theme()
	busy := a.obBusy()
	_, tryStep := obStepKind(a.ob.step)
	// Back's arrow in line with the body's text; Continue under ×.
	ui.Row().Style(style.Padding(px(t, sp3), px(t, sp3), px(t, sp3), px(t, obPadX)-t.Space(2.5)), style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
		if a.ob.step > 0 {
			ghostIconButton(icons.AltArrowLeft, i18n.T("Back")).Key("ob-back").Label(i18n.T("Back")).Disabled(busy).OnClick(func() {
				a.obGo(a.ob.step - 1)
			})
		}
		ui.Spacer()
		if busy {
			caption(i18n.T("Finish or cancel the try first.")).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
		}
		switch {
		case a.ob.step == obMore:
			primaryButton(i18n.T("Start using Auralink")).Key("ob-finish").OnClick(func() {
				a.closeOnboarding()
				a.navigate("/home")
			})
		case a.ob.step == obWelcome:
			ghostButton(i18n.T("Set up later")).Key("ob-later").Tooltip(i18n.T("Close the guide (Settings → General opens it again)")).OnClick(func() {
				a.closeOnboarding()
			})
			primaryButton(i18n.T("Get started")).Key("ob-start").OnClick(func() {
				a.obGo(a.ob.step + 1)
			})
		case tryStep && !a.ob.passed[a.ob.step]:
			ghostButton(i18n.T("Skip this step")).Key("ob-skip").Disabled(busy).OnClick(func() {
				a.obGo(a.ob.step + 1)
			})
			primaryButton(i18n.T("Continue")).Key("ob-continue").Disabled(true).Tooltip(i18n.T("A try that gives a result unlocks Continue"))
		default:
			primaryButton(i18n.T("Continue")).Key("ob-continue").Disabled(busy).OnClick(func() {
				a.obGo(a.ob.step + 1)
			})
		}
	})
}
