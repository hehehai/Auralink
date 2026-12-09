package main

// The kit's layout (ui_kit.go): the page header, cards, collapsible
// sections, form rows, search and filter bars, empty states.

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/icons"
)

// ---- Layout ----

// headerInset is the room page titles leave on their left for the window
// controls: updated by sidebarFrame, non-zero beside the icon rail.
var headerInset = ui.NewSignal[float32](0)

// pageHeader is a page's title bar, which drags the window: its title,
// then on the right what trailing builds (the page's one primary action,
// icon buttons, moreMenu).
func pageHeader(title string, trailing func()) {

	t := viewTheme()
	ui.Row().Style(
		s.Height(titleBarHeight),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			return s.Padding(0, px(t, sp4), 0, px(t, sp6)+headerInset.Get())
		}),
		s.Gap(px(t, sp2)),
	).DragWindow().Children(func() {
		ui.Text(title).Style(s.FontSize(px(t, fsTitle)), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1))
		if trailing != nil {
			trailing()
		}
	})
}

// card is a flat card: the page's background inside a hairline border,
// radius 12. Give it children.
func card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Style(
		s.Padding(px(t, sp4)),
		s.Gap(px(t, sp3)),
		s.Radius(px(t, radiusCard)),
		s.BorderWidth(1),
		s.BorderColor(uiTok.Line),
	)
}

// fillCard is a flat card on the subtle grey fill, without a border.
func fillCard() ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Style(
		s.Padding(px(t, sp4)),
		s.Gap(px(t, sp3)),
		s.Radius(px(t, radiusCard)),
		s.Background(uiTok.Subtle),
	)
}

// collapsible is a section that folds: a header row (chevron, title, and
// what trailing adds on the right, as a summary) that opens and closes
// it, and fn below it while open.
func collapsible(title string, open *ui.Signal[bool], trailing, fn func()) ui.Element {

	t := viewTheme()
	root := ui.Column().Style(s.NoShrink(true))
	root.Children(func() {
		parts := ui.CollapsibleBase(open)
		tr := parts.Trigger.Style(
			s.Gap(px(t, sp2)),
			s.Align(s.Center),
			s.Padding(px(t, 6), px(t, 4)),
			s.Radius(px(t, radiusControl)),
			s.Hover(s.Background(uiTok.Hover)),
		).Label(title)
		tr.Children(func() {
			ui.Icon(icons.AltArrowRight.Linear).Style(
				s.Width(px(t, 14)),
				s.Height(px(t, 14)),
				s.TextColor(uiTok.Text2),
				s.Rotate(func() float32 {
					if open.Get() {
						return 90
					}
					return 0
				}),
			)
			ui.Text(title).Style(s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1))
			if trailing != nil {
				trailing()
			}
		})
		parts.Panel(func(p ui.Element) {
			p.Style(s.Gap(px(t, sp3)), s.Padding(px(t, sp2), px(t, 4), px(t, 4)))
			fn()
		})
	})
	return root
}

// formRow is a setting: its name, a ⓘ with what it does (info, "" for
// none), and its control on the right.
func formRow(key, title, info string, control func()) {
	c := ui.Current()
	t := c.Theme()
	// The control goes under the name when both do not fit on a line.
	ui.Row().Key(key).Style(s.Wrap(true), s.GapX(px(t, sp4)), s.GapY(px(t, 6)), s.Align(s.Center), s.MinHeight(px(t, 32))).Children(func() {
		ui.Row().Style(s.Grow(1), s.Basis(px(t, 160)), s.MinWidth(px(t, 120)), s.Gap(px(t, 6)), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.MinWidth(0))
			if info != "" {
				infoTip(info)
			}
		})
		ui.Row().Style(s.Wrap(true), s.Gap(px(t, sp2)), s.Align(s.Center), s.Shrink(1), s.MinWidth(0)).Children(control)
	})
}

// fieldInfo is a labelled control with a ⓘ beside its label.
func fieldInfo(label, info string, control func()) {
	c := ui.Current()
	t := c.Theme()
	ui.Column().Style(s.Gap(px(t, 6))).Children(func() {
		ui.Row().Style(s.Gap(px(t, 6)), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.MinWidth(0))
			if info != "" {
				infoTip(info)
			}
		})
		control()
	})
}

// searchField is a text input with a magnifier before its text. It is
// as wide as its row allows, up to maxW (0: no limit); the input is
// returned for OnChange, Label…
func searchField(key string, value *ui.Signal[string], placeholder string, maxW float32) ui.Element {

	t := viewTheme()
	var in ui.Element
	attrs := []s.Attr{s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(px(t, 120)), s.Align(s.Stretch)}
	if maxW > 0 {
		attrs = append(attrs, s.MaxWidth(maxW))
	}
	box := ui.Row().Key(key + "-box").Style(attrs...)
	box.Children(func() {
		in = ui.TextInput(value).Placeholder(placeholder).Key(key).Label(placeholder).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Padding(t.Space(1.5), t.Space(2.5), t.Space(1.5), px(t, 30)),
		)
		ui.Column().Style(
			s.Position(s.Absolute),
			s.Left(0),
			s.Top(0),
			s.Bottom(0),
			s.Width(px(t, 30)),
			s.Align(s.Center),
			s.Justify(s.Center),
		).PassThrough(true).Children(func() {
			ui.Icon(icons.Magnifer.Linear).Style(s.Width(px(t, 14)), s.Height(px(t, 14)), s.TextColor(uiTok.Text3))
		})
	})
	return in
}

// filterBar is the bar of a page's search field and its filters
// (segmented controls, selects, a selection button): on one line when
// the search keeps 240 DIPs beside the filters (filtersW wide, in DIPs at
// 100 %) in room (the bar's width), else the search on a line of its own
// and the filters under it.
func filterBar(room func() float32, filtersW float32, search, filters func()) {

	t := viewTheme()
	ui.Show(
		func() bool { return room()-px(t, filtersW+sp2) >= px(t, 240) },
		func() {
			ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				search()
				filters()
			})
		},
		func() {
			ui.Column().Style(s.Gap(px(t, sp2)), s.NoShrink(true)).Children(func() {
				ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(search)
				ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(filters)
			})
		},
	)
}

// emptyState is a page's or a list's empty state: a large icon, a title,
// a line of text and actions (one primary at most).
func emptyState(ic icons.Icon, title, body string, actions func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(px(t, sp2)), s.Padding(px(t, sp6))).Children(func() {
		ui.Icon(ic.Linear).Style(s.Width(px(t, 36)), s.Height(px(t, 36)), s.TextColor(uiTok.Text3))
		ui.Text(title).Style(s.FontSize(px(t, fsSection)), s.FontWeight(600), s.TextAlign(s.Center))
		if body != "" {
			ui.Text(body).Style(s.TextColor(uiTok.Text2), s.TextAlign(s.Center), s.MaxWidth(px(t, 420)))
		}
		if actions != nil {
			ui.Row().Style(s.Gap(px(t, sp2)), s.Wrap(true), s.Justify(s.Center), s.Margin(px(t, sp2), 0, 0, 0)).Children(actions)
		}
	})
}
