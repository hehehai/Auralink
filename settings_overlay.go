package main

// Settings → Overlay style (/settings/overlay, M6): where the recording
// overlay shows (the bottom or the top of the display, how far from its
// edge), how opaque its face is, how round its corners are and whether it
// shows the recording's time (settings.Overlay), with a preview: the
// overlay's own pill, drawn as overlay.go draws it, over a desktop picture
// that shows through it blurred, as the desktop does through the real one,
// where the settings put it.
// A change moves the overlay at once when it shows; it is saved once the
// sliders rest.

import (
	_ "embed"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/overlay/layout"
	"github.com/hehehai/Auralink/internal/session"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/store"
)

// overlayForm is the section's controls.
type overlayForm struct {
	position *ui.Signal[int] // 0 bottom, 1 top
	opacity  *ui.Signal[float64]
	radius   *ui.Signal[float64]
	margin   *ui.Signal[float64]
	showTime *ui.Signal[bool]
	// saveAt is when the last change waits to be saved (zero: saved).
	saveAt time.Time
}

func (a *app) initOverlayForm() {
	f := &a.settingsForm.ovStyle
	if f.position != nil {
		return
	}
	f.position = ui.NewSignal(0)
	f.opacity = ui.NewSignal(0.85)
	f.radius = ui.NewSignal(18.0)
	f.margin = ui.NewSignal(24.0)
	f.showTime = ui.NewSignal(false)
}

// Bounds of the sliders (settings.normalize keeps wider ones).
const (
	ovMaxRadius = 26 // the pill's half height: rounder changes nothing
	ovMaxMargin = 240
	ovSaveDelay = 400 * time.Millisecond
)

// overlayPositions are the values of Overlay.Position, by segment.
var overlayPositions = []string{"bottom", "top"}

// loadOverlayForm sets the controls from the settings, unless a change
// waits to be saved (the sliders move).
func (a *app) loadOverlayForm() {
	a.initOverlayForm()
	f := &a.settingsForm.ovStyle
	if !f.saveAt.IsZero() {
		return
	}
	o := a.prefs.Overlay
	pos := 0
	if o.Position == "top" {
		pos = 1
	}
	f.position.Set(pos)
	f.opacity.Set(o.Opacity)
	f.radius.Set(o.Radius)
	f.margin.Set(o.Margin)
	f.showTime.Set(o.ShowTime)
}

// overlayEdited applies the controls: at once to the overlay and the
// preview, to the settings after ovSaveDelay without another change.
func (a *app) overlayEdited() {
	f := &a.settingsForm.ovStyle
	o := settings.Overlay{
		Position: overlayPositions[min(max(f.position.Peek(), 0), 1)],
		Opacity:  math.Round(f.opacity.Peek()*100) / 100,
		Radius:   math.Round(f.radius.Peek()),
		Margin:   math.Round(f.margin.Peek()),
		ShowTime: f.showTime.Peek(),
	}
	a.prefs.Overlay = o
	a.overlayRestyle() // overlay.go
	a.bump()
	if a.win == nil {
		a.updateSettings(func(s *settings.Settings) { s.Overlay = o })
		return
	}
	at := time.Now()
	f.saveAt = at
	time.AfterFunc(ovSaveDelay, func() {
		a.post(func() {
			if f.saveAt != at {
				return // a later change saves
			}
			f.saveAt = time.Time{}
			o := a.prefs.Overlay
			a.updateSettings(func(s *settings.Settings) { s.Overlay = o })
		})
	})
}

// overlaySettings is the Overlay style section of the settings dialog.
func (a *app) overlaySettings() {

	t := viewTheme()
	a.initOverlayForm()
	f := &a.settingsForm.ovStyle
	slider := func(key, label string, value *ui.Signal[float64], lo, hi, step float64, text func() string) {
		ui.Row().Style(style.Gap(px(t, sp3)), style.Align(style.Center)).Children(func() {
			ui.Slider(value, lo, hi).Key(key).Step(step).Label(label).Style(style.Width(px(t, 160)), style.Shrink(1), style.MinWidth(px(t, 100))).OnChange(func() {
				a.overlayEdited()
			})
			ui.Text(text).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2), style.Font("monospace"), style.Width(px(t, 40)), style.NoShrink(true), style.SingleLine(true))
		})
	}
	settingRow("ov-position", i18n.T("Position"), i18n.T("On the display under the pointer, centred."), func() {
		ui.Segmented(f.position, i18n.T("Bottom centre"), i18n.T("Top centre")).Key("ov-position-seg").Label(i18n.T("Position")).OnChange(func() {
			a.overlayEdited()
		})
	})
	settingRow("ov-margin", i18n.T("Distance from the edge"), i18n.T("From the bottom or the top of the screen, above the Dock and below the menu bar."), func() {
		slider("ov-margin-slider", i18n.T("Distance from the edge"), f.margin, 0, ovMaxMargin, 4, func() string { return fmt.Sprintf("%.0f", f.margin.Get()) })
	})
	settingRow("ov-opacity", i18n.T("Opacity"), i18n.T("Of the dark face over the blurred desktop: lower lets more of what is behind show through."), func() {
		slider("ov-opacity-slider", i18n.T("Opacity"), f.opacity, 0.5, 1, 0.05, func() string { return fmt.Sprintf("%.0f%%", f.opacity.Get()*100) })
	})
	settingRow("ov-radius", i18n.T("Corner radius"), i18n.T("The answer card takes the same corners."), func() {
		slider("ov-radius-slider", i18n.T("Corner radius"), f.radius, 0, ovMaxRadius, 1, func() string { return fmt.Sprintf("%.0f", f.radius.Get()) })
	})
	settingRow("ov-time", i18n.T("Show the recording time"), i18n.T("Off, the overlay shows only the feature's icon and the waveform."), func() {
		ui.Switch(f.showTime, "").Key("ov-time-switch").Label(i18n.T("Show the recording time")).OnChange(func() {
			a.overlayEdited()
		})
	})

	sectionTitle(i18n.T("Preview"))
	a.overlayPreview()
}

// previewSession is the recording the preview shows: Transcribe, seven
// seconds in, a few words on the waveform (bars 4 to 20 high, as speech
// moves them).
func previewSession() session.Snapshot {
	t0 := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	levels := []float64{0.22, 0.38, 0.52, 0.66, 0.3, 0.2, 0.36, 0.6, 0.76, 0.42, 0.22, 0.4, 0.58, 0.32, 0.24, 0.48}
	return session.Snapshot{Kind: store.KindTranscribe, State: session.Recording, StartedAt: t0, HeardAt: t0, StoppedAt: t0.Add(7 * time.Second), Levels: levels}
}

// The preview's background: a desktop picture (Voxt's, Apache-2.0: see
// NOTICE), decoded once.
//
//go:embed assets/overlay-preview-background.png
var ovPreviewPNG []byte

var ovPreviewBackground = sync.OnceValue(func() *ui.Bitmap {
	b, _ := ui.DecodeBitmap(ovPreviewPNG)
	return b
})

// The preview card: as wide as the section, ovPreviewH high, its corners
// ovPreviewRadius (Voxt's); the pill at least ovPreviewInset from its
// top or bottom edge.
const (
	ovPreviewH      = 150
	ovPreviewRadius = 18
	ovPreviewInset  = 12
)

// overlayPreview is the overlay's pill as it draws, at its size, in its
// dark theme, over a desktop picture that shows through it blurred (the
// desktop does, on the Mac), after Voxt's preview: where the settings put
// it (the bottom or the top, the distance from the edge to scale with the
// card), as opaque, as round, with the time when it shows it. A change
// shows at once.
func (a *app) overlayPreview() {

	t := viewTheme()
	f := &a.settingsForm.ovStyle
	cardH := px(t, ovPreviewH)
	room := max(cardH-layout.PillH-2*px(t, ovPreviewInset), 0)

	ui.Box().Key("ov-preview").Style(style.Width(style.Fill), style.MinWidth(0), style.Height(cardH), style.NoShrink(true), style.Radius(px(t, ovPreviewRadius)), style.Overflow(style.Clip), style.Background(style.RGB(40, 90, 170))).Label(i18n.T("Preview of the overlay")).Children(func() {
		if bg := ovPreviewBackground(); bg != nil {
			ui.Image(bg).Fit(ui.Cover).Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0))
		}
		ui.Dynamic(func() {
			// Track all preview-affecting signals directly.
			pos := f.position.Get()
			margin := f.margin.Get()
			opacity := f.opacity.Get()
			rad := f.radius.Get()
			showTime := f.showTime.Get()
			o := settings.Overlay{
				Position: overlayPositions[min(max(pos, 0), 1)],
				Opacity:  math.Round(opacity*100) / 100,
				Radius:   math.Round(rad),
				Margin:   math.Round(margin),
				ShowTime: showTime,
			}
			w := layout.RowWidth(o.ShowTime, 0) + 2*layout.PillPadX
			off := px(t, ovPreviewInset) + room*float32(min(max(o.Margin, 0), ovMaxMargin)/ovMaxMargin)
			radius := faceRadius(o, ovRecording, layout.PillH)
			placeAttrs := []style.Attr{style.Position(style.Absolute), style.Left(0), style.Right(0), style.Height(layout.PillH), style.Justify(style.Center)}
			if o.Position == "top" {
				placeAttrs = append(placeAttrs, style.Top(off))
			} else {
				placeAttrs = append(placeAttrs, style.Bottom(off))
			}
			// In the overlay's own theme, as the overlay window draws
			// (0.10 set it around the pill).
			ui.ThemeScope(overlayTheme(), func() {
				ui.Row().Style(placeAttrs...).Children(func() {
					ui.Box().Key("ov-preview-pill").Style(style.Width(float32(w)), style.Height(layout.PillH), style.NoShrink(true)).Children(func() {
						// The blur of what is under it, then the face, positioned
						// too to paint over the blur.
						ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Radius(radius)).Material(glass.Blur{Radius: 8})
						face := ui.Column().Key("ov-preview-face").Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0))
						faceStyle(face, o, ovRecording, layout.PillH).Children(func() {
							overlayPill(previewSession(), ovRecording, pillLook{time: o.ShowTime, w: w})
						})
					})
				})
			})
		})
	})
}
