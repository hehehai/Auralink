package main

// The kit's text, marks and chips (ui_kit.go), and notes on the page
// (banner, notice).

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
)

// ---- Text, marks and chips ----

// infoTipLift is how far (DIPs at 13 pt text) the ⓘ's circle rises to sit
// on the centre of the capitals beside it.
const infoTipLift = 0.5

// infoTip is a ⓘ that tells text as a tooltip, in place of a line of
// help under a control. It takes the keyboard focus, so the tip shows
// from the keyboard too.
func infoTip(text string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ui.ButtonBase().Style(
		style.Width(px(t, 18)),
		style.Height(px(t, 18)),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Radius(px(t, 9)),
		style.TextColor(uiTok.Text3),
		style.Hover(style.TextColor(uiTok.Text2)),
	).Label(text).Tooltip(text)
	b.Children(func() {
		// The line box of text sits a hair lower than its capitals, so the
		// circle is lifted to the capitals' centre (measured on the snapshots).
		ui.Icon(icons.InfoCircle.Linear).Style(
			style.Width(px(t, 14)),
			style.Height(px(t, 14)),
			style.Y(-px(t, infoTipLift)),
		)
	})
	return b
}

// truncText is a line of text that ends in "…" when it does not fit, and
// shows all of itself as a tooltip.
func truncText(s string) ui.Element {
	return ui.Text(s).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0)).Tooltip(s)
}

// caption is a secondary line (12, the secondary grey).
func caption(s string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Text(s).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2))
}

// sectionHeading is a heading inside a page or a dialog (15, semibold).
func sectionHeading(title string) ui.Element {

	t := viewTheme()
	return ui.Text(title).Style(style.FontSize(px(t, fsSection)), style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
}

// tagChip is a small grey label: a kind, a size, a tag.
func tagChip(text string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Text(text).Style(
		style.FontSize(px(t, fsMicro)),
		style.TextColor(uiTok.Text2),
		style.SingleLine(true),
		style.Padding(px(t, 1), px(t, 6)),
		style.Radius(px(t, 4)),
		style.Background(uiTok.Hover),
		style.NoShrink(true),
	)
}

// keycap is keys ("fn", "⌥ Space") as a key cap in a line of text:
// kbd's face at the text's size, for a shortcut the line tells to press.
func keycap(keys string) ui.Element {

	t := viewTheme()
	return ui.Text(keys).Style(
		style.FontSize(px(t, fsCaption)),
		style.FontWeight(600),
		style.TextColor(uiTok.Text),
		style.Padding(px(t, 1), px(t, 7)),
		style.Radius(px(t, 5)),
		style.Background(uiTok.Subtle),
		style.BorderWidth(1),
		style.BorderColor(uiTok.Line),
		style.SingleLine(true),
		style.NoShrink(true),
	)
}

// chip is a filter chip: plain text, on the grey fill while on; count
// ("" for none) follows its label in the tertiary grey.
func chip(label, count string, on bool) ui.Element {

	t := viewTheme()
	name := label
	if count != "" {
		name += " " + count
	}
	attrs := []style.Attr{
		style.Padding(px(t, 4), px(t, 10)),
		style.Radius(px(t, radiusControl)),
		style.Gap(px(t, 6)),
		style.Align(style.Center),
		style.NoShrink(true),
		style.Hover(style.Background(uiTok.Hover)),
		style.Pressed(style.Background(uiTok.Pressed)),
	}
	if on {
		attrs = append(attrs, style.Background(uiTok.Pressed))
	}
	b := ui.ButtonBase().Style(attrs...).Label(name).Checked(on)
	b.Children(func() {
		col := uiTok.Text2
		txAttrs := []style.Attr{style.FontSize(px(t, fsCaption)), style.SingleLine(true)}
		if on {
			col = uiTok.Text
			txAttrs = append(txAttrs, style.FontWeight(600))
		}
		txAttrs = append(txAttrs, style.TextColor(col))
		ui.Text(label).Style(txAttrs...)
		if count != "" {
			ui.Text(count).Style(style.FontSize(px(t, fsMicro)), style.TextColor(uiTok.Text3), style.SingleLine(true))
		}
	})
	return b
}

// statusDot is a 6 px dot of a state's colour.
func statusDot(col style.Color) ui.Element {

	t := viewTheme()
	return ui.Box().Style(style.Width(px(t, 6)), style.Height(px(t, 6)), style.Radius(px(t, 3)), style.Background(col), style.NoShrink(true))
}

// statusMark is a status icon (14) in col, then a short text (12) in col:
// "✓ Verified", "⚠ Not downloaded".
func statusMark(ic icons.Icon, col style.Color, text string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Row().Style(style.Gap(px(t, 4)), style.Align(style.Center), style.MinWidth(0)).Children(func() {
		ui.Icon(ic.Linear).Style(style.Width(px(t, 14)), style.Height(px(t, 14)), style.TextColor(col), style.NoShrink(true))
		ui.Text(text).Style(style.FontSize(px(t, fsCaption)), style.TextColor(col), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
	})
}

// iconMark is an icon (14) that says something as its tooltip and label:
// a rule that matched, a term that is off.
func iconMark(ic icons.Icon, col style.Color, tip string) ui.Element {

	t := viewTheme()
	b := ui.Box().Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Label(tip).Tooltip(tip)
	b.Children(func() {
		ui.Icon(ic.Linear).Style(style.Width(px(t, 14)), style.Height(px(t, 14)), style.TextColor(col))
	})
	return b
}

// ---- Notes on the page ----

// banner is a line of state the user should read now (a warning, a
// locked voice, a licence) on the subtle fill: an icon in col, the text,
// and trailing actions.
func banner(ic icons.Icon, col style.Color, text string, trailing func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Row().Style(
		style.Gap(px(t, sp2)),
		style.Align(style.Center),
		style.Padding(px(t, sp2), px(t, sp3)),
		style.Radius(px(t, radiusControl)),
		style.Background(uiTok.Subtle),
		style.Wrap(true),
	).Children(func() {
		ui.Icon(ic.Linear).Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.TextColor(col), style.NoShrink(true))
		ui.Text(text).Style(style.FontSize(px(t, fsCaption)), style.Grow(1), style.Basis(px(t, 240)), style.MinWidth(0))
		if trailing != nil {
			trailing()
		}
	})
}

// noticeKind is what a notice is about: it picks the icon and its colour.
type noticeKind int

const (
	noticeInfo noticeKind = iota
	noticeOK
	noticeWarn
	noticeError
)

// notice is a note on the page (a step's result, a warning): a
// banner with an ⓘ telling more ("" for none), the actions (buttons),
// and × when onClose is set.
func notice(key string, kind noticeKind, text, more string, actions, onClose func()) {
	ic, col := icons.InfoCircle, uiTok.Text2
	switch kind {
	case noticeOK:
		ic, col = icons.CheckCircle, uiTok.Success
	case noticeWarn:
		ic, col = icons.DangerTriangle, uiTok.Warning
	case noticeError:
		ic, col = icons.DangerCircle, uiTok.Danger
	}
	banner(ic, col, text, func() {
		if more != "" {
			infoTip(more).Key(key + "-info")
		}
		if actions != nil {
			actions()
		}
		if onClose != nil {
			iconButton(icons.Close, i18n.T("Dismiss")).Key(key + "-close").OnClick(onClose)
		}
	}).Key(key).Style(style.NoShrink(true))
}
