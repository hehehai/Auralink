package main

// The rows and titles every settings section and settings-like page builds
// from (shell_settings.go): a setting's row with its ⓘ, a row with a note
// under it, and section titles (with a tip, with an add button).

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/icons"
)

// settingRow is a setting: its name, a ⓘ telling what it does (desc, ""
// for none) and its control on the right (formRow in ui_layout.go).
func settingRow(key, title, desc string, control func()) {
	formRow(key, title, desc, control)
}

// settingRowNote is a setting whose description is a state to read at
// once (a path, what is missing, a version): it shows under the name.
func settingRowNote(key, title, note string, control func()) {
	settingRowNoteTip(key, title, "", note, control)
}

// settingRowNoteTip is settingRowNote with a ⓘ beside the name telling
// what the setting does (tip, "" for none).
func settingRowNoteTip(key, title, tip, note string, control func()) {
	c := ui.Current()
	t := c.Theme()
	ui.Row().Key(key).Style(s.Wrap(true), s.GapX(px(t, sp4)), s.GapY(px(t, 6)), s.Align(s.Center), s.MinHeight(px(t, 32))).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(px(t, 200)), s.MinWidth(px(t, 140)), s.Gap(px(t, 2))).Children(func() {
			if tip == "" {
				ui.Text(title)
			} else {
				ui.Row().Style(s.Gap(px(t, 6)), s.Align(s.Center)).Children(func() {
					ui.Text(title).Style(s.MinWidth(0))
					infoTip(tip)
				})
			}
			if note != "" {
				caption(note).Selectable()
			}
		})
		ui.Row().Style(s.Wrap(true), s.Gap(px(t, sp2)), s.Align(s.Center), s.Shrink(1), s.MinWidth(0)).Children(control)
	})
}

// sectionTitle heads a group of settings.
func sectionTitle(title string) {
	c := ui.Current()
	t := c.Theme()
	sectionTitleText(title).Style(s.Margin(px(t, sp2), 0, 0, 0))
}

func sectionTitleText(title string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Text(title).Style(s.FontSize(px(t, fsCaption)), s.FontWeight(600), s.TextColor(uiTok.Text2))
}

// sectionTitleTip is sectionTitle with a ⓘ beside it: the margin goes on
// the row, so the title and the ⓘ share one centre line.
func sectionTitleTip(title, tip string) {
	c := ui.Current()
	t := c.Theme()
	ui.Row().Style(s.Gap(px(t, 6)), s.Align(s.Center), s.Margin(px(t, sp2), 0, 0, 0)).Children(func() {
		sectionTitleText(title)
		infoTip(tip)
	})
}

// sectionTitleAdd is sectionTitleTip with a small Add button on the
// right of its row, for a card of items below it (shortcuts, apps), so
// the card holds only its items.
//
// The row is as wide as the card. As the title starts on the card's left
// edge, the button's label ends on its right edge: the button's right
// padding and hairline hang past it (its hover face shows in the page's
// margin). Its height past the ⓘ's 18 hangs out above and below, so the
// row stands as tall as sectionTitleTip's and the title does not move.
func sectionTitleAdd(key, title, tip, add string, onClick func()) {
	c := ui.Current()
	t := c.Theme()
	ui.Row().Style(s.Gap(px(t, 6)), s.Align(s.Center), s.Margin(px(t, sp2), 0, 0, 0)).Children(func() {
		sectionTitleText(title).Style(s.SingleLine(true), s.NoShrink(true))
		infoTip(tip).Style(s.NoShrink(true))
		ui.Spacer()
		quietButton(icons.Add, add).Key(key).Style(s.Margin(px(t, -3.5), -titleAddHang(t), px(t, -3.5), 0)).OnClick(onClick)
	})
}

// titleAddHang is how far sectionTitleAdd's button hangs past the card's
// right edge: quietButton's right padding and its hairline.
func titleAddHang(t *ui.Theme) float32 { return px(t, 10) + 1 }
