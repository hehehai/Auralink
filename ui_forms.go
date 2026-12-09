package main

// The kit's forms and dialogs (ui_kit.go): segmented controls, the number
// input, popovers with a footer, and the dialog frame.

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
)

// segmentedFit is ui.Segmented as wide as its segments, for a form's
// column: there a plain Segmented stretches across, its segments keeping
// their width and leaving the rest of the track empty.
func segmentedFit(selected *ui.Signal[int], labels ...string) ui.Element {
	return ui.Segmented(selected, labels...).Style(style.AlignSelf(style.Start))
}

// numOpts configure numberInput (set before it is built: Disabled also
// disables its steps). Width is the whole control's.
type numOpts struct {
	Label, Tooltip string
	Width          float32 // of the whole control; 0 for the default
	Disabled       bool
	Grow           bool // take the width the row leaves
	OnChange       func(float64)
}

// numberInput is a field for value in [lo, hi] by step, with a − and +
// as one stepper beside it, the field's height and in Solar's icons (the
// kit's replacement for ui.NumberInput, whose small text buttons do not
// line up with its field). Up and Down step while it has the focus.
func numberInput(value *ui.Signal[float64], lo, hi, step float64, o numOpts) ui.Element {

	t := viewTheme()
	decimals := 0
	if str := strconv.FormatFloat(step, 'f', -1, 64); strings.Contains(str, ".") {
		decimals = len(str) - strings.IndexByte(str, '.') - 1
	}
	format := func(v float64) string { return strconv.FormatFloat(v, 'f', decimals, 64) }
	text := ui.NewSignal(format(value.Peek()))
	focused := ui.NewSignal(false)

	set := func(v float64) {
		v = math.Max(lo, math.Min(hi, v))
		p := math.Pow(10, float64(decimals))
		v = math.Round(v*p) / p
		if v != value.Peek() {
			value.Set(v)
			if o.OnChange != nil {
				o.OnChange(v)
			}
		}
	}

	ui.Watch(func() float64 { return value.Get() }, func(v, _ float64) {
		if !focused.Peek() {
			text.Set(format(v))
		}
	})

	rowAttrs := []style.Attr{style.Gap(px(t, 4)), style.Align(style.Stretch), style.NoShrink(true)}
	if o.Grow {
		rowAttrs = append(rowAttrs, style.Grow(1), style.MinWidth(0))
	}
	row := ui.Row().Style(rowAttrs...)
	row.Children(func() {
		fieldW := px(t, 80)
		if o.Width > 0 {
			fieldW = max(o.Width-px(t, 4+28*2+3), px(t, 56))
		}
		in := ui.TextInput(text).Key("field").Label(o.Label).Disabled(o.Disabled).Style(
			style.Grow(1),
			style.Shrink(1),
			style.MinWidth(px(t, 56)),
			style.Width(fieldW),
		)
		in.OnChange(func() {
			str := text.Peek()
			if v, err := strconv.ParseFloat(strings.TrimSpace(str), 64); err == nil && v >= lo && v <= hi {
				set(v)
			}
		})
		in.OnFocus(func(f bool) {
			focused.Set(f)
			if !f {
				text.Set(format(value.Peek()))
			}
		})
		in.OnShortcut(0, ui.KeyUp, func() {
			set(value.Peek() + step)
			text.Set(format(value.Peek()))
		})
		in.OnShortcut(0, ui.KeyDown, func() {
			set(value.Peek() - step)
			text.Set(format(value.Peek()))
		})

		ui.Row().Key("steps").Style(
			style.Align(style.Stretch),
			style.Radius(px(t, radiusControl)),
			style.BorderWidth(1),
			style.BorderColor(uiTok.Line),
			style.NoShrink(true),
		).Children(func() {
			step1 := func(key string, ic icons.Icon, label string, delta float64, atLimit func() bool) {
				isOff := func() bool { return o.Disabled || atLimit() }
				b := ui.ButtonBase().Key(key).Style(
					style.Width(px(t, 28)),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Hover(style.Background(uiTok.Hover)),
					style.Pressed(style.Background(uiTok.Pressed)),
				).Label(label).Tooltip(label).Disabled(isOff)
				b.Children(func() {
					ui.Icon(ic.Linear).Style(
						style.Width(px(t, 14)),
						style.Height(px(t, 14)),
						style.TextColor(func() style.Color {
							if isOff() {
								return uiTok.Text3
							}
							return uiTok.Text2
						}),
					)
				})
				b.OnClick(func() {
					set(value.Peek() + delta)
					text.Set(format(value.Peek()))
				})
			}
			step1("minus", icons.Minus, i18n.T("Decrease"), -step, func() bool { return value.Get() <= lo })
			ui.Box().Style(style.Width(1), style.Background(uiTok.Line))
			step1("plus", icons.Add, i18n.T("Increase"), step, func() bool { return value.Get() >= hi })
		})
	})
	if o.Tooltip != "" {
		row.Tooltip(o.Tooltip)
	}
	return row
}

// popoverWithFooter is a popover's content: body in a scroll as tall as
// the window allows, and footer (Reset…) pinned under it, past a hairline,
// so it shows however long the body is.
func popoverWithFooter(key string, footer, body func()) {
	c := ui.Current()
	t := viewTheme()
	ui.Column().Key(key + "-pop-frame").Children(func() {
		ui.ScrollView().Key(key + "-pop-scroll").Style(
			style.MaxHeight(func() float32 {
				h := c.Size().Get().Height
				return max(px(t, 180), min(px(t, 420), h*0.4))
			}),
		).Children(body)
		ui.Divider()
		ui.Column().Key(key+"-pop-footer").Style(style.Padding(px(t, 10)), style.Align(style.Stretch)).Children(footer)
	})
}

// segmentedSome is ui.Segmented (as wide as its segments, as
// segmentedFit) whose segments may be off: off[i] true greys segment i
// out, and tips[i] ("" for none) says why, as its tooltip.
func segmentedSome(selected *ui.Signal[int], labels []string, off []bool, tips []string) ui.Element {

	t := viewTheme()
	parts := ui.SegmentedBase(selected)
	tr := parts.Group.Style(
		style.AlignSelf(style.Start),
		style.NoShrink(true),
		style.Align(style.Stretch),
		style.Padding(t.Space(0.5)),
		style.Gap(t.Space(0.5)),
		style.Radius(t.Radius),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
	)
	tr.Children(func() {
		for i, label := range labels {
			idx := i
			dis := i < len(off) && off[i]
			seg := parts.Segment().Style(
				style.Padding(t.Space(1), t.Space(3)),
				style.Radius(max(t.Radius-t.Space(0.5), 0)),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Dynamic(func() style.Attr {
					if selected.Get() == idx {
						face := style.LightDark(lightTokens.Bg, darkTokens.G[4])
						return style.Of(
							style.Background(face),
							style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: style.RGBA(0, 0, 0, 0.12)}),
						)
					}
					if dis {
						return style.Attr{}
					}
					return style.Of(
						style.Hover(style.Background(style.Palette.SurfaceHover)),
						style.Pressed(style.Background(style.Palette.SurfacePressed)),
					)
				}),
			).Label(label)
			if dis {
				seg.Disabled(true)
			}
			if i < len(tips) && tips[i] != "" {
				seg.Tooltip(tips[i])
			}
			seg.Children(func() {
				attrs := []style.Attr{style.SingleLine(true)}
				if dis {
					attrs = append(attrs, style.TextColor(uiTok.Text3))
				}
				ui.Text(label).Style(attrs...)
			})
		}
	})
	return tr
}

// dialogFrame is a dialog in the look of the Settings dialog: a panel
// over the dimmed page, at most width wide and as tall as its content up
// to the window's height less margins, with a title row (title, a
// caption under it, "" for none, and ×), body in a scroll, and footer
// (the dialog's actions: one primaryButton at most) pinned under a
// hairline. Escape, a click beside it or × close it (open.Set(false)).
func dialogFrame(key string, open *ui.Signal[bool], title, sub string, width float32, body, footer func()) {
	c := ui.Current()
	t := c.Theme()
	margin := px(t, sp6)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(style.RGBA(0, 0, 0, 0.32)))
		panel.Key(key).Style(
			style.Width(func() float32 { return min(c.Size().Get().Width-2*margin, width) }),
			style.MaxHeight(func() float32 { return c.Size().Get().Height - 2*margin }),
			style.Radius(px(t, radiusCard)),
			style.Background(uiTok.Bg),
			style.Overflow(style.Clip),
			style.Shadow(style.BoxShadow{X: 0, Y: 16, Blur: 48, Spread: 0, Color: style.RGBA(0, 0, 0, 0.28)}),
		).Label(title)
		ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Padding(px(t, sp4), px(t, sp3), px(t, sp2), px(t, sp6)), style.Gap(px(t, sp2))).Children(func() {
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(px(t, 2))).Children(func() {
					sectionHeading(title)
					if sub != "" {
						truncText(sub).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2))
					}
				})
				iconButton(icons.Close, i18n.T("Close")).Key(key + "-close").OnClick(func() {
					open.Set(false)
				})
			})
			ui.ScrollView().Key(key+"-body").Style(style.Grow(1), style.Shrink(1), style.MinHeight(0)).Children(func() {
				ui.Column().Style(style.Padding(px(t, sp2), px(t, sp6), px(t, sp4)), style.Gap(px(t, sp2))).Children(body)
			})
			ui.Box().Style(style.Height(1), style.Background(uiTok.Line), style.NoShrink(true))
			ui.Row().Key(key+"-footer").Style(style.NoShrink(true), style.Align(style.Center), style.Padding(px(t, sp3), px(t, sp6)), style.Gap(px(t, sp2))).Children(footer)
		})
	})
}
