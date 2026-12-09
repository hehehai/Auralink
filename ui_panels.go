package main

// The kit's side panels (ui_kit.go): an inline column beside the page when
// it fits, else a drawer under the header.

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
)

// ---- Side panels ----

// pageWidth is the width of the page beside the sidebar (or the rail).
func (a *app) pageWidth() float32 {
	c := a.mainCtx.Load()
	if c == nil {
		c = ui.Current()
	}
	t := c.Theme()
	w := c.Size().Get().Width
	side := px(t, sidebarWidth)
	if a.sideW != nil {
		side = a.sideW.Get()
	}
	if a.railMode() {
		side = px(t, railWidth)
	}
	return w - side
}

// panelFits says whether a side panel w wide fits beside the page while
// the page's main column keeps 480 DIPs; when it does not, the panel
// shows as a drawer over the page (sidePanel).
func (a *app) panelFits(w float32) bool {
	c := a.mainCtx.Load()
	if c == nil {
		c = ui.Current()
	}
	return a.pageWidth()-w >= px(c.Theme(), 480)
}

// sidePanel shows fn in a side panel w wide, at the right of the page:
// beside the main column when inline (a hairline, then a scrolling
// column; call it inside the page's body row), or else as a drawer over
// the page, under its header, which a click outside or Escape closes
// (close may be nil: then only the panel's own controls close it).
func sidePanel(key string, w float32, inline bool, label string, close func(), fn func()) {
	c := ui.Current()
	if inline {
		ui.Box().Style(s.Width(1), s.Background(uiTok.Line), s.NoShrink(true))
		ui.ScrollView().Key(key).Style(s.Width(w), s.NoShrink(true)).Label(label).Children(fn)
		return
	}
	ui.Overlay(func() {
		panel := ui.ScrollView().Key(key+"-drawer").Style(
			s.Position(s.Absolute),
			s.Right(0),
			s.Top(titleBarHeight),
			s.Width(w),
			s.Height(func() float32 { return c.Size().Get().Height - titleBarHeight }),
			s.Background(uiTok.Bg),
			s.BorderColor(uiTok.Line),
			s.Shadow(s.BoxShadow{X: -8, Y: 0, Blur: 24, Spread: 0, Color: s.RGBA(0, 0, 0, 0.12)}),
			s.BorderWidth(0, 0, 0, 1),
		).Label(label)
		if close != nil {
			panel.OnPressOutside(close).OverlayShortcut(0, ui.KeyEscape, close)
		}
		panel.Children(fn)
	})
}

// panelHeader is a side panel's title row: the title (15, semibold) and
// a close icon button.
func panelHeader(title string, close func()) {

	t := viewTheme()
	ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
		sectionHeading(title).Style(s.Grow(1))
		iconButton(icons.Close, i18n.T("Close")).Key("panel-close").OnClick(func() {
			close()
		})
	})
}

// panelState is a page's side panel (an inspector, a list, a step's
// settings): shown beside the main column when both fit, else hidden and
// opened by its toggle as a drawer over the page.
type panelState struct {
	open *ui.Signal[bool]
	set  *ui.Signal[bool]
}

func (sp *panelState) init() {
	if sp.open == nil {
		sp.open = ui.NewSignal(false)
	}
	if sp.set == nil {
		sp.set = ui.NewSignal(false)
	}
}

func (sp *panelState) setOpen(on bool) {
	sp.init()
	sp.open.Set(on)
	sp.set.Set(true)
}

func (sp *panelState) isShown(inline bool) bool {
	sp.init()
	if sp.set.Get() {
		return sp.open.Get()
	}
	return inline
}

// layout says whether the panel, width wide, fits beside a main column
// of at least minMain (inline), and whether it shows.
func (sp *panelState) layout(a *app, width, minMain float32) (inline, shown bool) {
	inline = a.pageWidth()-width >= minMain
	return inline, sp.isShown(inline)
}

// toggle is the panel's header button (an inspector's toggle): ic on the
// pressed face while the panel shows.
func (sp *panelState) toggle(a *app, width, minMain float32, ic icons.Icon, showTip, hideTip string) {
	sp.init()
	ui.Dynamic(func() {
		_, shown := sp.layout(a, width, minMain)
		tip := showTip
		if shown {
			tip = hideTip
		}
		panelToggle(ic, shown, tip).Key("panel-toggle").OnClick(func() {
			sp.setOpen(!shown)
		})
	})
}

// view builds the panel when it shows: sidePanel on the right (beside the
// main column, or a drawer), or the same on the left (call it where the
// panel goes in the page's row).
func (sp *panelState) view(a *app, key, label string, left bool, width, minMain float32, build func()) {
	sp.init()
	c := ui.Current()
	t := viewTheme()
	hide := func() { sp.setOpen(false) }
	ui.Show(
		func() bool {
			_, shown := sp.layout(a, width, minMain)
			return shown
		},
		func() {
			ui.Show(
				func() bool {
					inline, _ := sp.layout(a, width, minMain)
					return inline
				},
				func() {
					if !left {
						sidePanel(key, width, true, label, hide, build)
						return
					}
					ui.ScrollView().Key(key).Style(s.Width(width), s.NoShrink(true)).Label(label).Children(build)
					ui.Box().Style(s.Width(1), s.Background(uiTok.Line), s.NoShrink(true))
				},
				func() {
					if !left {
						sidePanel(key, width, false, label, hide, build)
						return
					}
					ui.Overlay(func() {
						panel := ui.ScrollView().Key(key+"-drawer").Style(
							s.Position(s.Absolute),
							s.Left(0),
							s.Top(titleBarHeight),
							s.Width(func() float32 { return min(width, c.Size().Get().Width-px(t, 48)) }),
							s.Height(func() float32 { return c.Size().Get().Height - titleBarHeight }),
							s.Background(uiTok.Bg),
							s.BorderColor(uiTok.Line),
							s.Shadow(s.BoxShadow{X: 8, Y: 0, Blur: 24, Spread: 0, Color: s.RGBA(0, 0, 0, 0.12)}),
							s.BorderWidth(0, 1, 0, 0),
						).Label(label).OnPressOutside(hide).OverlayShortcut(0, ui.KeyEscape, hide)
						panel.Children(build)
					})
				},
			)
		},
	)
}
