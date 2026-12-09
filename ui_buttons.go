package main

// The kit's buttons by rank (ui_kit.go): primary, record, secondary and
// ghost buttons, menus that drop down, icon buttons and toggles, the "⋯"
// menu, and the play buttons.

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
)

// ---- Buttons by rank ----

// labelIcon is the size of an icon beside a button's label: no taller than
// the label's line (13 pt is a 15.3 DIP line on the Mac), so a button with
// an icon stands as tall as one without.
func labelIcon(t *ui.Theme) float32 { return t.FontSize * 1.15 }

var (
	inkButtonStyle = s.Of(
		s.Background(uiTok.Ink),
		s.TextColor(uiTok.OnInk),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		s.Hover(s.Background(uiTok.InkHover)),
		s.Pressed(s.Background(uiTok.InkPressed)),
	)
	recordButtonStyle = s.Of(
		s.Background(uiTok.Record),
		s.TextColor(s.Hex("#ffffff")),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		s.Hover(s.Background(s.LightDark(
			lightTokens.Record.Mix(s.Hex("#000000"), 0.1),
			darkTokens.Record.Mix(s.Hex("#000000"), 0.1),
		))),
		s.Pressed(s.Background(s.LightDark(
			lightTokens.Record.Mix(s.Hex("#000000"), 0.2),
			darkTokens.Record.Mix(s.Hex("#000000"), 0.2),
		))),
	)
)

// primaryButton is the view's one core action (Generate, Export, Start):
// MyGo's primary button in ink, near-black (near-white in the dark).
func primaryButton(label string) ui.Element {
	return ui.PrimaryButton(label).Style(inkButtonStyle)
}

// primaryIconButton is primaryButton with an icon before its label.
func primaryIconButton(ic icons.Icon, label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ui.PrimaryButton("").Style(inkButtonStyle).Label(label)
	b.Children(func() {
		ui.Icon(ic.Linear).Style(s.Width(labelIcon(t)), s.Height(labelIcon(t)))
		ui.Text(label).Style(s.SingleLine(true))
	})
	return b
}

// recordButton is a record or destructive action (Record, Stop
// recording, Erase…): MyGo's primary button in the red-orange.
func recordButton(label string) ui.Element {
	return ui.PrimaryButton(label).Style(recordButtonStyle)
}

// secondaryIconButton is a secondary button (ui.Button's look) with an
// icon before its label.
func secondaryIconButton(ic icons.Icon, label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ui.Button("").Label(label)
	b.Children(func() {
		ui.Icon(ic.Linear).Style(s.Width(labelIcon(t)), s.Height(labelIcon(t)))
		ui.Text(label).Style(s.SingleLine(true))
	})
	return b
}

// ghostButton is a quiet action: no face until the pointer is on it.
func ghostButton(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ghostBase().Style(s.Padding(t.Space(1.5), t.Space(2.5))).Label(label)
	b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	return b
}

// ghostIconButton is a ghost button with an icon before its label.
func ghostIconButton(ic icons.Icon, label string) ui.Element {
	c := ui.Current()
	return ghostIconButtonSized(ic, label, labelIcon(c.Theme()))
}

// ghostIconButtonSized is ghostIconButton with its icon at size: smaller
// for glyphs that fill their box (Play, Stop).
func ghostIconButtonSized(ic icons.Icon, label string, size float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ghostBase().Style(s.Padding(t.Space(1.5), t.Space(2.5)), s.Gap(t.Space(1.5))).Label(label)
	b.Children(func() {
		ui.Icon(ic.Linear).Style(s.Width(size), s.Height(size), s.TextColor(uiTok.Text2))
		ui.Text(label).Style(s.SingleLine(true))
	})
	return b
}

// labelOrIcon is a ghost button with an icon and its label, or only the
// icon (with the label as its tooltip) when narrow.
func labelOrIcon(ic icons.Icon, label string, narrow bool) ui.Element {
	if narrow {
		return iconButton(ic, label)
	}
	return ghostIconButton(ic, label).Label(label)
}

// dropButton is a ghost button that opens a menu or a popover: its icon,
// its label and a chevron. Its label names it.
func dropButton(ic icons.Icon, label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ghostBase().Style(s.Padding(t.Space(1.5), t.Space(2)), s.Gap(t.Space(1.5)), s.MinWidth(0), s.Shrink(1)).Label(label)
	b.Children(func() {
		ui.Icon(ic.Linear).Style(s.Width(labelIcon(t)), s.Height(labelIcon(t)), s.TextColor(uiTok.Text2))
		ui.Text(label).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
		ui.Icon(icons.AltArrowDown.Linear).Style(s.Width(px(t, 12)), s.Height(px(t, 12)), s.TextColor(uiTok.Text3))
	})
	return b
}

// dropText is a ghost button that opens a menu: its label and a
// chevron, on the grey fill while on (a filter is set).
func dropText(label string, on bool) ui.Element {

	t := viewTheme()
	attrs := []s.Attr{
		s.Padding(px(t, 4), px(t, 6), px(t, 4), px(t, 10)),
		s.Gap(px(t, sp1)),
		s.Align(s.Center),
		s.MinWidth(0),
		s.Shrink(1),
	}
	if on {
		attrs = append(attrs, s.Background(uiTok.Pressed))
	}
	b := ghostBase().Style(attrs...).Label(label)
	b.Children(func() {
		col := uiTok.Text2
		if on {
			col = uiTok.Text
		}
		ui.Text(label).Style(s.FontSize(px(t, fsCaption)), s.TextColor(col), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
		ui.Icon(icons.AltArrowDown.Linear).Style(s.Width(px(t, 12)), s.Height(px(t, 12)), s.TextColor(uiTok.Text3))
	})
	return b
}

// quietButton is an action in a row of dropText filters (Reset): the
// same size, type and colour as they are, so the row keeps its height
// when it appears.
func quietButton(ic icons.Icon, label string) ui.Element {

	t := viewTheme()
	b := ghostBase().Style(s.Padding(px(t, 4), px(t, 10), px(t, 4), px(t, 8)), s.Gap(px(t, sp1)), s.Align(s.Center), s.NoShrink(true)).Label(label)
	b.Children(func() {
		ui.Icon(ic.Linear).Style(s.Width(px(t, 12)), s.Height(px(t, 12)), s.TextColor(uiTok.Text3))
		ui.Text(label).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text2), s.SingleLine(true))
	})
	return b
}

// ghostBase is the face of ghost and icon buttons.
func ghostBase() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// A clear hairline: ghost buttons stand as tall as ui.Button (which
	// has a visible one) and line up beside it.
	return ui.ButtonBase().Style(
		s.Radius(px(t, radiusControl)),
		s.TextColor(uiTok.Text),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		s.Hover(s.Background(uiTok.Hover)),
		s.Pressed(s.Background(uiTok.Pressed)),
	)
}

// iconButton is a square ghost button showing only an icon; tip names it
// (for the tooltip, assistive technology and tests).
func iconButton(ic icons.Icon, tip string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ghostBase().Style(
		s.Width(px(t, 28)),
		s.Height(px(t, 28)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(uiTok.Text2),
		s.Hover(s.Background(uiTok.Hover), s.TextColor(uiTok.Text)),
		s.Pressed(s.Background(uiTok.Pressed), s.TextColor(uiTok.Text)),
	).Label(tip).Tooltip(tip)
	b.Children(func() {
		ui.Icon(ic.Linear).Style(s.Width(px(t, 16)), s.Height(px(t, 16)))
	})
	return b
}

// iconToggle is an icon button for something on or off (Star, the
// inspector): Bold and in the pressed face while on.
func iconToggle(ic icons.Icon, on bool, tip string) ui.Element {

	t := viewTheme()
	col := uiTok.Text2
	attrs := []s.Attr{
		s.Width(px(t, 28)),
		s.Height(px(t, 28)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Hover(s.Background(uiTok.Hover), s.TextColor(uiTok.Text)),
		s.Pressed(s.Background(uiTok.Pressed), s.TextColor(uiTok.Text)),
	}
	if on {
		col = uiTok.Text
		attrs = append(attrs, s.Background(uiTok.Pressed))
	}
	attrs = append(attrs, s.TextColor(col))
	b := ghostBase().Style(attrs...).Label(tip).Tooltip(tip).Checked(on)
	b.Children(func() {
		ui.Icon(ic.Get(on)).Style(s.Width(px(t, 16)), s.Height(px(t, 16)))
	})
	return b
}

// panelToggle is the header button that shows or hides a side panel
// (an inspector, a page's list): its icon (panel-left or
// panel-right, the side of the panel) on the pressed face while the
// panel shows.
func panelToggle(ic icons.Icon, shown bool, tip string) ui.Element {
	b := iconButton(ic, tip).Checked(shown)
	if shown {
		b.Style(s.Background(uiTok.Pressed))
	}
	return b
}

// moreMenu is the "⋯" overflow menu of a view, a card or a row: the
// secondary actions that do not need a button of their own.
func moreMenu(tip string, build func(m *ui.Menu)) ui.Element {
	if tip == "" {
		tip = i18n.T("More actions")
	}
	return iconButton(icons.MenuDots, tip).Menu(build)
}

// playButton is the round ink play button of a recording: Pause
// (or Stop, with stop) while it plays. size is in DIPs at 100 %.
func playButton(playing, stop bool, size float32) ui.Element {

	t := viewTheme()
	label, ic := i18n.T("Play"), icons.Play
	if playing {
		label, ic = i18n.T("Pause"), icons.Pause
		if stop {
			label, ic = i18n.T("Stop"), icons.Stop
		}
	}
	b := ui.ButtonBase().Style(
		s.Width(px(t, size)),
		s.Height(px(t, size)),
		s.Radius(px(t, size/2)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Background(uiTok.Ink),
		s.Hover(s.Background(uiTok.InkHover)),
		s.Pressed(s.Background(uiTok.InkPressed)),
	).Label(label).Tooltip(label)
	b.Children(func() {
		ui.Icon(ic.Bold).Style(s.Width(px(t, size*0.44)), s.Height(px(t, size*0.44)), s.TextColor(uiTok.OnInk))
	})
	return b
}

// playToggle is a small play / pause icon button: playTip while
// stopped, pauseTip while playing (the label follows).
func playToggle(playing bool, playTip, pauseTip string) ui.Element {
	if playing {
		return iconButton(icons.Pause, pauseTip)
	}
	return iconButton(icons.Play, playTip)
}
